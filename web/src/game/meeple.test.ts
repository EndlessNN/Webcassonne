import { describe, expect, it } from 'vitest'
import type { GameView } from '../api/types'
import { meepleTargets } from './meeple'

const IRYNA = 'iryna'
const OLEG = 'oleg'
const PLACED = { x: 0, y: -1 }

// gameView — Ірина поклала E 180° над D: місто (0) з'єдналося з містом D, поле (1); обидва вільні.
function gameView(patch: Partial<GameView> = {}): GameView {
  return {
    phase: 'PLACE_MEEPLE',
    turnNumber: 2,
    currentPlayerId: IRYNA,
    deckCount: 69,
    currentTile: { tileTypeId: 'E' },
    discardedTiles: [],
    legalPlacements: [],
    legalMeepleSegments: [0, 1],
    tiles: [
      { x: 0, y: 0, tileTypeId: 'D', rotation: 0 },
      { x: 0, y: -1, tileTypeId: 'E', rotation: 180 },
    ],
    meeples: [],
    lastTurnScores: [],
    finalScores: null,
    ...patch,
  }
}

describe('meepleTargets', () => {
  it('активний гравець бачить маркери допустимих сегментів', () => {
    expect(meepleTargets(gameView(), IRYNA, PLACED)).toEqual({ cell: PLACED, segments: [0, 1] })
  })

  it('об’єкт уже зайнятий: маркери лише з legalMeepleSegments сервера', () => {
    expect(meepleTargets(gameView({ legalMeepleSegments: [1] }), IRYNA, PLACED)?.segments).toEqual([1])
  })

  it('інші гравці не бачать маркерів', () => {
    expect(meepleTargets(gameView(), OLEG, PLACED)).toBeNull()
  })

  it('немає вільних міплів або всі об’єкти зайняті — маркерів немає', () => {
    expect(meepleTargets(gameView({ legalMeepleSegments: [] }), IRYNA, PLACED)).toBeNull()
  })

  it('фаза PLACE_TILE', () => {
    expect(meepleTargets(gameView({ phase: 'PLACE_TILE' }), IRYNA, PLACED)).toBeNull()
  })

  it('невідомо, куди покладено тайл', () => {
    expect(meepleTargets(gameView(), IRYNA, null)).toBeNull()
  })
})
