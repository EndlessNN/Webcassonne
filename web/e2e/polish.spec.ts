// Екран партії після полірування (spec game-screen, зміна polish-final-ui): рамка останнього тайла (US-15),
// «До центру» (US-08), заголовок вкладки (US-07), підказка про очки (US-20), банер переможця і «Нова кімната» (US-23),
// банер перерваної партії. Написи — дослівно з web/src/pages і web/src/game/screen.ts.
import { expect, test, type Page } from '@playwright/test'
import { clickOnBoard, closePlayerPages, createRoom, joinByLink, newPlayerPage } from './helpers.ts'

test.afterEach(closePlayerPages)

const DECK_SIZE = 6 // DEMO_DECK_SIZE у playwright.config.ts
const MAX_TURNS = 3 * DECK_SIZE
const HINT_LINE = /^\+\d+ (Олег|Ірина) — (дорога|місто|монастир)$/

/** Сума «Очки» в табло. */
async function totalScore(page: Page): Promise<number> {
  let sum = 0
  for (const row of await page.getByRole('table').filter({ hasText: 'Міпли' }).locator('tbody tr').all()) {
    sum += Number((await row.locator('td').allInnerTexts())[3])
  }
  return sum
}

/** Хід завершено для цього вікна: або черга перейшла, або партія скінчилася. */
function turnSettled(page: Page, mine: boolean) {
  const next = mine ? page.getByText('Ваш хід', { exact: true }) : page.getByText(/^Хід: /)
  return expect(next.or(page.getByText('Партію завершено'))).toBeVisible()
}

test('демо-партія: останній тайл, «До центру», заголовок вкладки, підказка про очки, банер переможця', async ({
  browser,
}) => {
  const oleg = await newPlayerPage(browser)
  const iryna = await newPlayerPage(browser)
  await joinByLink(oleg, '/r/PLAY22', 'Олег')
  await joinByLink(iryna, '/r/PLAY22', 'Ірина')
  await oleg.getByRole('button', { name: 'Почати гру' }).click()
  for (const page of [oleg, iryna]) await expect(page.getByTestId('placed-tile')).toHaveCount(1)

  // На полі лише стартовий тайл — рамки немає.
  for (const page of [oleg, iryna]) await expect(page.getByTestId('last-tile')).toHaveCount(0)

  // US-07: «Ваш хід — Webcassonne» лише в активного гравця.
  const olegFirst = await oleg.getByText('Ваш хід', { exact: true }).isVisible()
  const [first, second] = olegFirst ? [oleg, iryna] : [iryna, oleg]
  await expect(first).toHaveTitle('Ваш хід — Webcassonne')
  await expect(second).toHaveTitle('Webcassonne')

  // US-08 «До центру»: після перетягування стартовий тайл повертається на місце.
  const start = first.locator('[data-testid="placed-tile"][data-x="0"][data-y="0"]')
  const home = await start.boundingBox()
  const board = await first.locator('svg.board').boundingBox()
  if (!home || !board) throw new Error('поля не видно')
  await first.mouse.move(board.x + 40, board.y + 40)
  await first.mouse.down()
  await first.mouse.move(board.x + 160, board.y + 100, { steps: 5 })
  await first.mouse.up()
  const moved = await start.boundingBox()
  expect(Math.abs(moved!.x - home.x)).toBeGreaterThan(50)
  await first.getByRole('button', { name: 'До центру' }).click()
  const back = await start.boundingBox()
  expect(back!.x).toBeCloseTo(home.x, 0)
  expect(back!.y).toBeCloseTo(home.y, 0)

  let tiles = 1
  let turns = 0
  let hintsSeen = 0
  while (!(await oleg.getByText('Партію завершено').isVisible())) {
    turns++
    expect(turns, `після ${MAX_TURNS} ходів немає «Партію завершено»`).toBeLessThanOrEqual(MAX_TURNS)
    const olegTurn = await oleg.getByText('Ваш хід', { exact: true }).isVisible()
    const [active, passive] = olegTurn ? [oleg, iryna] : [iryna, oleg]
    await expect(active).toHaveTitle('Ваш хід — Webcassonne')
    await expect(passive).toHaveTitle('Webcassonne')
    const scoreBefore = await totalScore(active)

    const cells = active.getByTestId('legal-cell')
    for (let r = 0; r < 4 && (await cells.count()) === 0; r++) {
      await active.getByRole('button', { name: 'Повернути' }).click()
    }
    const target = cells.first()
    const [x, y] = [await target.getAttribute('data-x'), await target.getAttribute('data-y')]
    await clickOnBoard(active, target)

    // US-15: рамка — навколо щойно покладеного тайла в обох вікнах.
    tiles++
    for (const page of [oleg, iryna]) {
      await expect(page.getByTestId('placed-tile')).toHaveCount(tiles)
      const last = page.getByTestId('last-tile')
      await expect(last).toHaveCount(1)
      await expect(last).toHaveAttribute('data-x', x!)
      await expect(last).toHaveAttribute('data-y', y!)
    }

    const markers = active.getByRole('button', { name: /^Поставити міпла/ })
    if ((await markers.count()) > 0) await clickOnBoard(active, markers.first())
    else await active.getByRole('button', { name: 'Без міпла' }).click()
    await turnSettled(active, false)
    await turnSettled(passive, true)

    // US-20: якщо хід приніс очки і партія триває — обидва вікна бачать підказку «+N <нікнейм> — <тип>».
    // Колода випадкова, тож хід з очками може не трапитися; тоді підказку перевіряє ручний чекліст.
    const finished = await oleg.getByText('Партію завершено').isVisible()
    if (!finished && (await totalScore(active)) > scoreBefore) {
      hintsSeen++
      for (const page of [oleg, iryna]) {
        const hint = page.getByTestId('score-hint')
        await expect(hint).toBeVisible()
        for (const line of await hint.locator('p').allInnerTexts()) expect(line).toMatch(HINT_LINE)
      }
    }
  }
  test.info().annotations.push({ type: 'підказок про очки', description: String(hintsSeen) })

  // US-23: банер з переможцями, що збігаються з 🏆 у фінальній таблиці; підказки немає; заголовок без «Ваш хід».
  for (const page of [oleg, iryna]) {
    const winners: string[] = []
    for (const row of await page.getByRole('table').filter({ hasText: 'Разом' }).locator('tbody tr').all()) {
      const name = (await row.locator('td').first().innerText()).trim()
      if (name.includes('🏆')) winners.push(name.replace('🏆', '').trim())
    }
    const banner = `${winners.length > 1 ? 'Переможці' : 'Переможець'}: ${winners.join(', ')}`
    await expect(page.getByText(banner, { exact: true })).toBeVisible()
    await expect(page.getByTestId('score-hint')).toHaveCount(0)
    await expect(page).toHaveTitle('Webcassonne')
  }

  // «Нова кімната» → головна.
  await oleg.getByRole('link', { name: 'Нова кімната' }).click()
  await expect(oleg).toHaveURL(/\/$/)
  await expect(oleg.getByRole('button', { name: 'Створити кімнату' })).toBeVisible()
})

test('перервана партія: банер «Партію перервано» і «Нова кімната»', async ({ browser }) => {
  const oleg = await newPlayerPage(browser)
  const iryna = await newPlayerPage(browser)
  const link = await createRoom(oleg, 'Олег')
  await joinByLink(iryna, link, 'Ірина')
  await oleg.getByRole('button', { name: 'Почати гру' }).click()
  await expect(iryna.getByText('У стопці: 70')).toBeVisible()

  await iryna.close()
  await expect(oleg.getByText('Партію перервано')).toBeVisible({ timeout: 5_000 })
  await expect(oleg).toHaveTitle('Webcassonne')
  await oleg.getByRole('link', { name: 'Нова кімната' }).click()
  await expect(oleg).toHaveURL(/\/$/)
  await expect(oleg.getByRole('button', { name: 'Створити кімнату' })).toBeVisible()
})
