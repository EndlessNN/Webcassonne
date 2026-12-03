// Лобі у двох вікнах (ADR-0009, матриця «Лобі»): US-01, US-02, US-03, US-04, US-05 «Недостатньо гравців».
// Написи — дослівно з web/src/pages і AC docs/requirements.md.
import { expect, test } from '@playwright/test'

test('організатор створює кімнату, друг входить за посиланням з буфера обміну, обидва бачать список', async ({ browser, baseURL }) => {
  const olegCtx = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'] })
  const irynaCtx = await browser.newContext()
  const oleg = await olegCtx.newPage()
  const iryna = await irynaCtx.newPage()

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

  await olegCtx.close()
  await irynaCtx.close()
})
