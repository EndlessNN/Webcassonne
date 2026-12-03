// Спільні кроки E2E (ADR-0009). Написи — дослівно з web/src/pages.
import { expect, type Browser, type Page } from '@playwright/test'

/** Нове вікно (окремий контекст = окремий гравець) з дозволом на буфер обміну. */
export async function newPlayerPage(browser: Browser): Promise<Page> {
  const ctx = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'] })
  return ctx.newPage()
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
