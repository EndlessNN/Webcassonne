// Граничні сценарії (ADR-0009, матриця «Помилки входу», «Перервана партія»): US-03 «Нікнейм зайнятий»,
// «Партія вже почалася», ABANDONED з docs/api.md. Тексти — з docs/api.md і web/src/pages.
import { expect, test } from '@playwright/test'
import { closePlayerPages, createRoom, expectNoTurnActions, joinByLink, newPlayerPage } from './helpers.ts'

test.afterEach(closePlayerPages)

test('зайнятий нікнейм, вхід у почату партію і перервана партія', async ({ browser }) => {
  const oleg = await newPlayerPage(browser)
  const iryna = await newPlayerPage(browser)
  const late = await newPlayerPage(browser)
  const link = await createRoom(oleg, 'Олег')
  await joinByLink(iryna, link, 'Ірина')

  // US-03 «Нікнейм зайнятий»: без урахування регістру.
  await late.goto(link)
  await late.getByLabel('Нікнейм').fill('олег')
  await late.getByRole('button', { name: 'Приєднатися' }).click()
  await expect(late.getByText('Цей нікнейм уже зайнятий у кімнаті')).toBeVisible()

  // US-03 «Партія вже почалася»: сторінка запрошення почату партію.
  await oleg.getByRole('button', { name: 'Почати гру' }).click()
  await expect(iryna.getByText('У стопці: 70')).toBeVisible()
  await late.goto(link)
  await expect(late.getByText('Партія вже почалася')).toBeVisible()

  // ABANDONED: закриття вкладки одного гравця перериває партію для всіх (≈ 2 с, LeaveGrace).
  await iryna.close()
  await expect(oleg.getByText('Партію перервано')).toBeVisible({ timeout: 5_000 }) // крок 25: ≤ 5 с
  await expectNoTurnActions(oleg)
})
