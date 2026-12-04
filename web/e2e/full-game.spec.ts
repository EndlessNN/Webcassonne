// Повна партія в демо-кімнаті двома вікнами (ADR-0009, матриця «Повна партія», «Чужий хід»):
// US-05, US-07, US-09, US-11…US-16, US-20, US-21…US-23. Очок не обчислюємо: колода випадкова, числа перевіряють
// Go-тести; тут — інваріанти, які мають виконуватися за будь-якої колоди.
import { expect, test, type Page } from '@playwright/test'
import { clickOnBoard, closePlayerPages, expectNoTurnActions, joinByLink, newPlayerPage } from './helpers.ts'

test.afterEach(closePlayerPages)

const DECK_SIZE = 6 // DEMO_DECK_SIZE у playwright.config.ts
const MAX_TURNS = 3 * DECK_SIZE // нескінченний цикл має стати падінням з поясненням, а не таймаутом

/** Табло без позначки «(ви)», яка різна у вікнах. */
async function scoreboard(page: Page): Promise<string> {
  return (await page.getByRole('table').filter({ hasText: 'Міпли' }).innerText()).replaceAll(' (ви)', '')
}

async function deckCount(page: Page): Promise<number> {
  const text = await page.getByText(/^У стопці: \d+$/).innerText()
  return Number(text.replace('У стопці: ', ''))
}

/** Хід завершено для цього вікна: або черга перейшла, або партія скінчилася. */
function turnSettled(page: Page, mine: boolean) {
  const next = mine ? page.getByText('Ваш хід') : page.getByText(/^Хід: /)
  return expect(next.or(page.getByText('Партію завершено'))).toBeVisible()
}

test('партія в демо-кімнаті до фінальної таблиці: обидва вікна бачать однаковий стан', async ({ browser }) => {
  const oleg = await newPlayerPage(browser)
  const iryna = await newPlayerPage(browser)
  await joinByLink(oleg, '/r/PLAY22', 'Олег')
  await joinByLink(iryna, '/r/PLAY22', 'Ірина')
  // ADR-0008: організатор демо-кімнати — перший, хто приєднався.
  await expect(oleg.getByText('Олег — організатор')).toBeVisible()
  await oleg.getByRole('button', { name: 'Почати гру' }).click()

  // US-05 «Успішний старт»: поле зі стартовим тайлом, 7 міплів і 0 очок, у стопці DECK_SIZE − 1.
  for (const page of [oleg, iryna]) {
    await expect(page.getByTestId('placed-tile')).toHaveCount(1)
    await expect(page.getByText(`У стопці: ${DECK_SIZE - 1}`)).toBeVisible()
  }
  expect(await scoreboard(oleg)).toBe(await scoreboard(iryna))

  let tiles = 1
  let prevDeck = DECK_SIZE - 1
  let turns = 0
  while (!(await oleg.getByText('Партію завершено').isVisible())) {
    turns++
    expect(turns, `після ${MAX_TURNS} ходів немає «Партію завершено»`).toBeLessThanOrEqual(MAX_TURNS)
    // US-07: рівно одне вікно бачить «Ваш хід», інше — «Хід: <нікнейм>» і жодних дій.
    const olegTurn = await oleg.getByText('Ваш хід').isVisible()
    const [active, passive] = olegTurn ? [oleg, iryna] : [iryna, oleg]
    await expect(active.getByText('Ваш хід')).toBeVisible()
    await expect(passive.getByText(/^Хід: /)).toBeVisible()
    await expectNoTurnActions(passive)

    // US-10, US-11: якщо в поточному обертанні підсвіченої клітинки немає — «Повернути».
    const cells = active.getByTestId('legal-cell')
    for (let r = 0; r < 4 && (await cells.count()) === 0; r++) {
      await active.getByRole('button', { name: 'Повернути' }).click()
    }
    await clickOnBoard(active, cells.first())

    // US-12, US-15: тайл з'являється в обох вікнах.
    tiles++
    for (const page of [oleg, iryna]) await expect(page.getByTestId('placed-tile')).toHaveCount(tiles)

    // US-13 / US-14: міпл на перший доступний об'єкт, інакше «Без міпла».
    const markers = active.getByRole('button', { name: /^Поставити міпла/ })
    if ((await markers.count()) > 0) await clickOnBoard(active, markers.first())
    else await active.getByRole('button', { name: 'Без міпла' }).click()

    await turnSettled(active, false)
    await turnSettled(passive, true)

    // US-15, US-16, US-20: однакове табло (міпли, очки), лічильник стопки не зростає, однакові міпли на полі.
    expect(await scoreboard(active)).toBe(await scoreboard(passive))
    expect(await active.getByTestId('meeple').count()).toBe(await passive.getByTestId('meeple').count())
    const deck = await deckCount(active)
    expect(deck).toBeLessThanOrEqual(prevDeck)
    expect(await deckCount(passive)).toBe(deck)
    prevDeck = deck
  }

  expect(turns, "зіграно жодного ходу").toBeGreaterThan(0)

  // US-21…US-23: «Партію завершено» і однакова фінальна таблиця в обох вікнах.
  for (const page of [oleg, iryna]) {
    await expect(page.getByText('Партію завершено')).toBeVisible()
    await expectNoTurnActions(page)
  }
  const finalOleg = oleg.getByRole('table').filter({ hasText: 'Разом' })
  const finalIryna = iryna.getByRole('table').filter({ hasText: 'Разом' })
  expect(await finalOleg.innerText()).toBe(await finalIryna.innerText())

  // Рахунок з табло: нікнейм → «Очки».
  const scores = new Map<string, number>()
  for (const row of await oleg.getByRole('table').filter({ hasText: 'Міпли' }).locator('tbody tr').all()) {
    const cells = await row.locator('td').allInnerTexts()
    scores.set(cells[1].replace(' (ви)', '').trim(), Number(cells[3]))
  }
  const rows = await finalOleg.locator('tbody tr').all()
  expect(rows).toHaveLength(2)
  const parsed: { name: string; winner: boolean; parts: number[]; total: number }[] = []
  for (const row of rows) {
    const [name, road, city, monastery, field, total] = await row.locator('td').allInnerTexts()
    parsed.push({ name: name.replace(' 🏆', '').trim(), winner: name.includes('🏆'), parts: [road, city, monastery, field].map(Number), total: Number(total) })
  }
  const best = Math.max(...parsed.map((p) => p.total))
  parsed.forEach((p, i) => {
    // «Розбивка сходиться із загальним рахунком»: Дороги + Міста + Монастирі + Поля = Разом = «Очки» в табло.
    expect(p.parts.reduce((a, b) => a + b, 0), `${p.name}: розбивка`).toBe(p.total)
    expect(p.total, `${p.name}: «Разом» = «Очки»`).toBe(scores.get(p.name))
    // Відсортовано за спаданням, 🏆 — у всіх з найбільшим «Разом» (нічия — обидва).
    if (i > 0) expect(p.total).toBeLessThanOrEqual(parsed[i - 1].total)
    expect(p.winner, `${p.name}: 🏆`).toBe(p.total === best)
  })
})
