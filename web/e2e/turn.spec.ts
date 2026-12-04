// Перший хід у звичайній кімнаті з повною стопкою (ADR-0009; ручний чекліст, кроки 13, 16–22, 24):
// US-05 «Успішний старт», US-07, US-08, US-10, US-11, US-12, US-14, US-15, US-16. Тексти — з AC і docs/api.md.
import { expect, test, type Page } from '@playwright/test'
import { closePlayerPages, clickCell, createRoom, expectNoTurnActions, joinByLink, legalCells, newPlayerPage } from './helpers.ts'

test.afterEach(closePlayerPages)

/** Рядки табло: нікнейм (без «(ви)»), міпли, очки, колір значка. */
async function players(page: Page) {
  const rows = []
  for (const row of await page.getByRole('table').first().locator('tbody tr').all()) {
    const cells = await row.locator('td').allInnerTexts()
    const color = await row.locator('.swatch').evaluate((el) => getComputedStyle(el).backgroundColor)
    rows.push({ name: cells[1].replace(' (ви)', '').trim(), meeples: Number(cells[2]), score: Number(cells[3]), color })
  }
  return rows
}

const rotationOf = (page: Page) => page.getByTestId('current-tile').locator('g').first().getAttribute('transform')

test('перший хід: старт, обертання, помилки розміщення, тайл, «Без міпла», перетягування поля', async ({ browser }) => {
  const oleg = await newPlayerPage(browser)
  const iryna = await newPlayerPage(browser)
  const link = await createRoom(oleg, 'Олег')
  await joinByLink(iryna, link, 'Ірина')
  await oleg.getByRole('button', { name: 'Почати гру' }).click()

  // Крок 13 (US-05 «Успішний старт», AC: ≤ 2 с): стартовий тайл, різні кольори, по 7 міплів і 0 очок, «У стопці: 70».
  for (const page of [oleg, iryna]) {
    await expect(page.getByTestId('placed-tile')).toHaveCount(1, { timeout: 2_000 })
    await expect(page.getByText('У стопці: 70')).toBeVisible()
    const rows = await players(page)
    expect(rows.map((r) => [r.meeples, r.score])).toEqual([[7, 0], [7, 0]])
    expect(new Set(rows.map((r) => r.color)).size).toBe(2)
  }
  // US-07: рівно одне вікно бачить «Ваш хід», інше — «Хід: <нікнейм>».
  const olegTurn = await oleg.getByText('Ваш хід').isVisible()
  const [active, passive] = olegTurn ? [oleg, iryna] : [iryna, oleg]
  const activeName = olegTurn ? 'Олег' : 'Ірина'
  await expect(active.getByText('Ваш хід')).toBeVisible()
  await expect(passive.getByText(`Хід: ${activeName}`)).toBeVisible()

  // Крок 16 (US-07 «Чужий хід», US-11 «Чужий хід»): у неактивного немає дій, клік по полю тайла не кладе.
  await expectNoTurnActions(passive)
  await clickCell(passive, 1, 0)
  await expect(passive.getByTestId('placed-tile')).toHaveCount(1)
  await expect(active.getByTestId('placed-tile')).toHaveCount(1)

  // Крок 17 (US-10 «Поворот на 90°»): тайл повертається за годинниковою стрілкою.
  await expect.poll(() => rotationOf(active)).toBe('rotate(0 50 50)')
  await active.getByRole('button', { name: 'Повернути' }).click()
  await expect.poll(() => rotationOf(active)).toBe('rotate(90 50 50)')
  // Крок 18 (US-10 «Повний оберт»): R чотири рази (зокрема «к» на українській розкладці) — та сама орієнтація.
  await active.keyboard.press('r')
  await active.keyboard.press('R')
  // keyboard.press не знає кириличних клавіш, тож «к» і «К» — keydown з тим самим key, що дає українська розкладка.
  for (const key of ['к', 'К']) await active.evaluate((k) => window.dispatchEvent(new KeyboardEvent('keydown', { key: k })), key)
  await expect.poll(() => rotationOf(active)).toBe('rotate(90 50 50)')

  // Крок 19 (US-12 «Недопустима позиція»): сусідня клітинка без підсвітки — «Сторони тайлів мають збігатися».
  // Шукаємо обертання, у якому хоча б одна сусідня клітинка стартового тайла не підсвічена.
  const neighbours = ['0,-1', '1,0', '0,1', '-1,0']
  let illegal: string | undefined
  for (let r = 0; r < 4 && !illegal; r++) {
    const legal = await legalCells(active)
    illegal = neighbours.find((n) => !legal.has(n))
    if (!illegal) await active.getByRole('button', { name: 'Повернути' }).click()
  }
  expect(illegal, 'у кожному обертанні всі сусідні клітинки підсвічені').toBeDefined()
  const [ix, iy] = illegal!.split(',').map(Number)
  await clickCell(active, ix, iy)
  await expect(active.getByText('Сторони тайлів мають збігатися')).toBeVisible()
  // Крок 20 (US-12 «Клітинка без сусідів»): далеко від тайлів — «Тайл має межувати з іншим тайлом».
  await clickCell(active, 3, 0)
  await expect(active.getByText('Тайл має межувати з іншим тайлом')).toBeVisible()
  await expect(active.getByTestId('placed-tile')).toHaveCount(1)

  // Крок 21 (US-12 «Допустима позиція», US-15 ≤ 2 с): тайл на підсвіченій клітинці в обох вікнах, далі — міпл.
  if ((await active.getByTestId('legal-cell').count()) === 0) await active.getByRole('button', { name: 'Повернути' }).click()
  await active.getByTestId('legal-cell').first().click()
  for (const page of [active, passive]) await expect(page.getByTestId('placed-tile')).toHaveCount(2, { timeout: 2_000 })
  await expect(active.getByText(/^Тайл покладено\./)).toBeVisible()
  await expect(passive.getByRole('button', { name: /^Поставити міпла/ })).toHaveCount(0)

  // Крок 22 (US-14 «Пропуск», US-16): «Без міпла» — хід переходить, міплів 7, стопка зменшилась.
  await active.getByRole('button', { name: 'Без міпла' }).click()
  await expect(passive.getByText('Ваш хід')).toBeVisible({ timeout: 2_000 })
  await expect(active.getByText(/^Хід: /)).toBeVisible()
  for (const page of [active, passive]) {
    expect((await players(page)).map((r) => r.meeples)).toEqual([7, 7])
    const deck = Number((await page.getByText(/^У стопці: \d+$/).innerText()).replace('У стопці: ', ''))
    expect(deck).toBeLessThan(70)
  }

  // Крок 24 (US-08): перетягування поля зсуває видиму область за мишею, тайли не зсуваються один відносно одного.
  const tiles = active.getByTestId('placed-tile')
  const before = await Promise.all([tiles.nth(0).boundingBox(), tiles.nth(1).boundingBox()])
  const board = await active.locator('svg.board').boundingBox()
  if (!board || !before[0] || !before[1]) throw new Error('поля не видно')
  const start = { x: board.x + 40, y: board.y + 40 }
  await active.mouse.move(start.x, start.y)
  await active.mouse.down()
  await active.mouse.move(start.x + 60, start.y + 30, { steps: 5 })
  await active.mouse.move(start.x + 120, start.y + 60, { steps: 5 })
  await active.mouse.up()
  const after = await Promise.all([tiles.nth(0).boundingBox(), tiles.nth(1).boundingBox()])
  for (let i = 0; i < 2; i++) {
    expect(after[i]!.x - before[i]!.x).toBeCloseTo(120, -1)
    expect(after[i]!.y - before[i]!.y).toBeCloseTo(60, -1)
  }
  await expect(tiles).toHaveCount(2)
  await expectNoTurnActions(active)
})
