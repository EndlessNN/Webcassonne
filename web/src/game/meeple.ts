import type { GameView } from '../api/types'
import type { Cell } from './highlight'

export interface MeepleTargets {
  cell: Cell
  segments: number[]
}

// US-13: де показати маркери для міпла. Сегменти бере лише з legalMeepleSegments сервера (зайнятість клієнт
// не перевіряє): лише активному гравцю, лише у фазі PLACE_MEEPLE і лише на тайлі, який він щойно поклав.
// placed — клітинка останнього place_tile цього гравця в цьому ході; room_state її не містить (design.md, рішення 5).
export function meepleTargets(game: GameView, youPlayerId: string, placed: Cell | null): MeepleTargets | null {
  if (game.currentPlayerId !== youPlayerId || game.phase !== 'PLACE_MEEPLE' || !placed) return null
  if (game.legalMeepleSegments.length === 0) return null
  return { cell: placed, segments: game.legalMeepleSegments }
}
