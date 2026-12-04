// Лобі у двох вікнах (ADR-0009, матриця «Лобі»): US-01, US-02, US-03, US-04, US-05 «Недостатньо гравців».
// Написи — дослівно з web/src/pages і AC docs/requirements.md.
import { expect, test } from '@playwright/test'
import { closePlayerPages, createRoom, joinByLink, newPlayerPage } from './helpers.ts'

test.afterEach(closePlayerPages)

test('організатор створює кімнату, друг входить за посиланням з буфера обміну, обидва бачать список', async ({ browser, baseURL }) => {
  const oleg = await newPlayerPage(browser)
  const iryna = await newPlayerPage(browser)

  // US-01: кімната лише з нікнеймом; творець — організатор.
  await oleg.goto('/')
  await oleg.getByLabel('Нікнейм').fill('Олег')
  await oleg.getByRole('button', { name: 'Створити кімнату' }).click()
  await expect(oleg.getByRole('heading', { name: /^Лобі кімнати [A-Z0-9]{6}$/ })).toBeVisible()
  await expect(oleg.getByRole('heading', { name: 'Гравці (1 з 5)' })).toBeVisible()
  await expect(oleg.getByText('Олег — організатор')).toBeVisible()
  // US-05 «Недостатньо гравців»: самому почати не можна.
  await expect(oleg.getByRole('button', { name: 'Почати гру' })).toBeDisabled()
  await expect(oleg.getByText('Потрібно щонайменше 2 гравці')).toBeVisible()

  // US-02: посилання копіюється однією кнопкою; беремо його з буфера обміну, а не будуємо з коду.
  await oleg.getByRole('button', { name: 'Скопіювати посилання' }).click()
  await expect(oleg.getByText('Скопійовано')).toBeVisible()
  const link = await oleg.evaluate(() => navigator.clipboard.readText())
  expect(link).toMatch(new RegExp(`^${baseURL}/r/[A-Z0-9]{6}$`))

  // US-03: вхід за посиланням з нікнеймом.
  await iryna.goto(link)
  await iryna.getByLabel('Нікнейм').fill('Ірина')
  await iryna.getByRole('button', { name: 'Приєднатися' }).click()
  await expect(iryna.getByText('Очікуємо, поки організатор почне гру')).toBeVisible()

  // US-04: новий гравець з'являється в усіх без перезавантаження.
  for (const page of [oleg, iryna]) {
    await expect(page.getByRole('heading', { name: 'Гравці (2 з 5)' })).toBeVisible()
    await expect(page.getByText('Олег — організатор')).toBeVisible()
    await expect(page.getByRole('listitem').filter({ hasText: 'Ірина' })).toBeVisible()
  }
  // Кнопка старту — лише в організатора, і тепер активна.
  await expect(iryna.getByRole('button', { name: 'Почати гру' })).toHaveCount(0)
  await expect(oleg.getByRole('button', { name: 'Почати гру' })).toBeEnabled()

})

// Ручний чекліст, кроки 1–2 (US-01 «Порожній нікнейм», «Задовгий нікнейм»): текст сервера під полем, кімнати немає.
test('валідація нікнейму на головній', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Створити кімнату' }).click()
  await expect(page.getByRole('alert')).toHaveText('Введіть нікнейм')
  await page.getByLabel('Нікнейм').fill('а'.repeat(21))
  await page.getByRole('button', { name: 'Створити кімнату' }).click()
  await expect(page.getByRole('alert')).toHaveText('Нікнейм — від 1 до 20 символів')
  await expect(page.getByRole('heading', { name: /^Лобі кімнати / })).toHaveCount(0)
})

// Крок 6 (US-02, запасний шлях): буфер обміну недоступний (як на http за IP у мережі) — поле з виділеним посиланням.
test('буфер обміну недоступний — посилання для ручного копіювання', async ({ page, baseURL }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, 'clipboard', { value: { writeText: () => Promise.reject(new Error('недоступно')) } })
  })
  await page.goto('/')
  await page.getByLabel('Нікнейм').fill('Олег')
  await page.getByRole('button', { name: 'Створити кімнату' }).click()
  await page.getByRole('button', { name: 'Скопіювати посилання' }).click()
  const input = page.getByLabel('Скопіюйте посилання вручну:')
  await expect(input).toHaveValue(new RegExp(`^${baseURL}/r/[A-Z0-9]{6}$`))
  // Текст виділено, щоб одразу натиснути Ctrl+C.
  const selected = await input.evaluate((el: HTMLInputElement) => el.selectionStart === 0 && el.selectionEnd === el.value.length)
  expect(selected).toBe(true)
  await expect(page.getByText('Скопійовано')).toHaveCount(0)
})

// Кроки 9–11 (US-03 «Кімната заповнена», US-04): п'ятеро в лобі, шостий не входить; хто закрив вкладку — зникає
// за ≤ 5 с (AC US-04), організатор лишається.
test("п'ятеро в лобі, шостий — «Кімната заповнена», закриті вкладки зникають зі списку", async ({ browser }) => {
  const oleg = await newPlayerPage(browser)
  const link = await createRoom(oleg, 'Олег')
  const others = []
  for (const name of ['Ірина', 'Андрій', 'Марта', 'Тарас']) {
    const page = await newPlayerPage(browser)
    await joinByLink(page, link, name)
    others.push(page)
    // US-04: новий гравець з'являється в організатора не пізніше ніж за 2 с.
    await expect(oleg.getByRole('listitem').filter({ hasText: name })).toBeVisible({ timeout: 2_000 })
  }
  await expect(oleg.getByRole('heading', { name: 'Гравці (5 з 5)' })).toBeVisible()

  const sixth = await newPlayerPage(browser)
  await sixth.goto(link)
  await expect(sixth.getByText('Кімната заповнена (максимум 5 гравців)')).toBeVisible()

  for (const page of others.slice(1)) await page.close()
  await expect(oleg.getByRole('heading', { name: 'Гравці (2 з 5)' })).toBeVisible({ timeout: 5_000 })
  for (const name of ['Андрій', 'Марта', 'Тарас']) await expect(oleg.getByRole('listitem').filter({ hasText: name })).toHaveCount(0)
  await expect(oleg.getByText('Олег — організатор')).toBeVisible()
})

// Крок 12 (US-03 «Кімнати не існує»): повідомлення і посилання на головну.
test('неіснуюча кімната — «Кімнату не знайдено» і перехід на головну', async ({ page }) => {
  await page.goto('/r/ZZZZZZ')
  await expect(page.getByText('Кімнату не знайдено')).toBeVisible()
  await page.getByRole('link', { name: 'На головну' }).click()
  await expect(page.getByRole('button', { name: 'Створити кімнату' })).toBeVisible()
})
