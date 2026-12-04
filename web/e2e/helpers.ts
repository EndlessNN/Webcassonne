// Спільні кроки E2E (ADR-0009). Написи — дослівно з web/src/pages.
import { expect, type Browser, type BrowserContext, type Locator, type Page } from '@playwright/test'

const opened: BrowserContext[] = []

/** Нове вікно (окремий контекст = окремий гравець) з дозволом на буфер обміну. */
export async function newPlayerPage(browser: Browser): Promise<Page> {
  const ctx = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'] })
  opened.push(ctx)
  return ctx.newPage()
}

/** Закриває вікна, відкриті newPlayerPage: вкладки одного тесту не живуть під час наступного. */
export async function closePlayerPages(): Promise<void> {
  await Promise.all(opened.splice(0).map((ctx) => ctx.close()))
}

/** Вхід за посиланням-запрошенням з нікнеймом (US-03); чекає на лобі. */
export async function joinByLink(page: Page, link: string, nickname: string): Promise<void> {
  await page.goto(link)
  await page.getByLabel('Нікнейм').fill(nickname)
  await page.getByRole('button', { name: 'Приєднатися' }).click()
  await expect(page.getByRole('heading', { name: /^Лобі кімнати / })).toBeVisible()
}

/** Створення кімнати (US-01) і посилання з буфера обміну (US-02). */
export async function createRoom(page: Page, nickname: string): Promise<string> {
  await page.goto('/')
  await page.getByLabel('Нікнейм').fill(nickname)
  await page.getByRole('button', { name: 'Створити кімнату' }).click()
  await page.getByRole('button', { name: 'Скопіювати посилання' }).click()
  await expect(page.getByText('Скопійовано')).toBeVisible()
  return page.evaluate(() => navigator.clipboard.readText())
}

/** Кнопки й маркери дій ходу: у неактивного гравця їх немає (US-07, US-11). */
export async function expectNoTurnActions(page: Page): Promise<void> {
  await expect(page.getByRole('button', { name: 'Повернути' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Без міпла' })).toHaveCount(0)
  await expect(page.getByTestId('legal-cell')).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^Поставити міпла/ })).toHaveCount(0)
}

/** Центр клітинки поля (x, y) на екрані — від покладеного тайла як опори (тайл — квадрат клітинки). */
export async function cellCenter(page: Page, x: number, y: number): Promise<{ x: number; y: number }> {
  const ref = page.getByTestId('placed-tile').first()
  const [rx, ry] = [Number(await ref.getAttribute('data-x')), Number(await ref.getAttribute('data-y'))]
  const box = await ref.boundingBox()
  if (!box) throw new Error('покладеного тайла не видно на екрані')
  return { x: box.x + (x - rx + 0.5) * box.width, y: box.y + (y - ry + 0.5) * box.height }
}

/** Клік у клітинку поля (x, y), зокрема непідсвічену. */
export async function clickCell(page: Page, x: number, y: number): Promise<void> {
  const c = await cellCenter(page, x, y)
  await page.mouse.click(c.x, c.y)
}

/** Координати підсвічених клітинок «x,y» (US-11). */
export async function legalCells(page: Page): Promise<Set<string>> {
  const out = new Set<string>()
  for (const cell of await page.getByTestId('legal-cell').all()) {
    out.add(`${await cell.getAttribute('data-x')},${await cell.getAttribute('data-y')}`)
  }
  return out
}

/**
 * Клік по клітинці або маркеру на полі. Якщо ціль поза видимою частиною SVG (випадкова колода витягла ланцюжок
 * тайлів за край), спершу перетягуємо поле так, щоб ціль опинилася в центрі, — як зробив би гравець (US-08).
 * Прокрутити вміст SVG Playwright не може, тож без цього клік чекав би до тайм-ауту.
 */
export async function clickOnBoard(page: Page, target: Locator): Promise<void> {
  const board = await page.locator('svg.board').boundingBox()
  const box = await target.boundingBox()
  if (!board || !box) throw new Error('поля або цілі не видно')
  const [cx, cy] = [box.x + box.width / 2, box.y + box.height / 2]
  const margin = 20
  const inside =
    cx > board.x + margin && cx < board.x + board.width - margin && cy > board.y + margin && cy < board.y + board.height - margin
  if (!inside) {
    // Перетягування починається в центрі поля: ціль поза видимою частиною, тож під курсором її маркера немає.
    const [sx, sy] = [board.x + board.width / 2, board.y + board.height / 2]
    await page.mouse.move(sx, sy)
    await page.mouse.down()
    await page.mouse.move(sx + (sx - cx) / 2, sy + (sy - cy) / 2, { steps: 5 })
    await page.mouse.move(sx + (sx - cx), sy + (sy - cy), { steps: 5 })
    await page.mouse.up()
  }
  await target.click()
}
