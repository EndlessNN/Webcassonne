import { describe, expect, it } from 'vitest'
import type { FinalScore, PlayerView, RoomView } from '../api/types'
import { lastTile, scoreHintLines, tabTitle, winnerBanner, winnerNames } from './screen'

// Екран партії (spec game-screen). Очікування — літерали з AC US-23 і зі spec цієї зміни.

const player = (id: string, nickname: string, seat: number): PlayerView => ({
  id,
  nickname,
  color: null,
  seat,
  meeplesInSupply: 7,
  score: 0,
})
const OLEG = player('oleg', 'Олег', 0)
const IRYNA = player('iryna', 'Ірина', 1)
const ANDRIY = player('andriy', 'Андрій', 2)
const PLAYERS = [OLEG, IRYNA, ANDRIY]

describe('lastTile (US-15)', () => {
  it('лише стартовий тайл — рамки немає', () => {
    expect(lastTile([{ x: 0, y: 0, tileTypeId: 'D', rotation: 0 }])).toBeNull()
  })

  it('кілька тайлів — останній у порядку кладіння', () => {
    expect(
      lastTile([
        { x: 0, y: 0, tileTypeId: 'D', rotation: 0 },
        { x: 1, y: 0, tileTypeId: 'U', rotation: 90 },
        { x: 0, y: -1, tileTypeId: 'E', rotation: 180 },
      ]),
    ).toEqual({ x: 0, y: -1, tileTypeId: 'E', rotation: 180 })
  })
})

describe('scoreHintLines (US-20)', () => {
  it('завершене місто з двох тайлів', () => {
    expect(scoreHintLines([{ playerId: 'oleg', category: 'CITY', points: 4 }], PLAYERS)).toEqual(['+4 Олег — місто'])
  })

  it('нічия на дорозі з 3 тайлів — два рядки в порядку сервера', () => {
    expect(
      scoreHintLines(
        [
          { playerId: 'oleg', category: 'ROAD', points: 3 },
          { playerId: 'iryna', category: 'ROAD', points: 3 },
        ],
        PLAYERS,
      ),
    ).toEqual(['+3 Олег — дорога', '+3 Ірина — дорога'])
  })

  it('усі типи об’єктів українською', () => {
    expect(
      scoreHintLines(
        [
          { playerId: 'andriy', category: 'MONASTERY', points: 9 },
          { playerId: 'iryna', category: 'FIELD', points: 6 },
        ],
        PLAYERS,
      ),
    ).toEqual(['+9 Андрій — монастир', '+6 Ірина — поле'])
  })

  it('хід без очок — підказки немає', () => {
    expect(scoreHintLines([], PLAYERS)).toEqual([])
  })
})

const final = (playerId: string, total: number, winner: boolean): FinalScore => ({
  playerId,
  road: total,
  city: 0,
  monastery: 0,
  field: 0,
  total,
  winner,
})

describe('winnerNames і winnerBanner (US-23)', () => {
  it('перемога одного гравця: Олег — 78, Ірина — 65, Андрій — 59', () => {
    const names = winnerNames([final('oleg', 78, true), final('iryna', 65, false), final('andriy', 59, false)], PLAYERS)
    expect(names).toEqual(['Олег'])
    expect(winnerBanner(names)).toBe('Переможець: Олег')
  })

  it('нічия: Олег та Ірина по 70, Андрій — 60', () => {
    const names = winnerNames([final('oleg', 70, true), final('iryna', 70, true), final('andriy', 60, false)], PLAYERS)
    expect(names).toEqual(['Олег', 'Ірина'])
    expect(winnerBanner(names)).toBe('Переможці: Олег, Ірина')
  })
})

describe('tabTitle (US-07)', () => {
  const room = (status: RoomView['status'], currentPlayerId: string, you: string): RoomView => ({
    code: 'PLAY22',
    status,
    hostPlayerId: 'oleg',
    youPlayerId: you,
    players: [OLEG, IRYNA],
    game: {
      phase: 'PLACE_TILE',
      turnNumber: 3,
      currentPlayerId,
      deckCount: 10,
      currentTile: null,
      discardedTiles: [],
      legalPlacements: [],
      legalMeepleSegments: [],
      tiles: [],
      meeples: [],
      lastTurnScores: [],
      finalScores: null,
    },
  })

  it('мій хід', () => {
    expect(tabTitle(room('PLAYING', 'iryna', 'iryna'))).toBe('Ваш хід — Webcassonne')
  })

  it('чужий хід', () => {
    expect(tabTitle(room('PLAYING', 'iryna', 'oleg'))).toBe('Webcassonne')
  })

  it('партію завершено або перервано', () => {
    expect(tabTitle(room('FINISHED', 'iryna', 'iryna'))).toBe('Webcassonne')
    expect(tabTitle(room('ABANDONED', 'iryna', 'iryna'))).toBe('Webcassonne')
  })

  it('лобі', () => {
    expect(tabTitle({ ...room('LOBBY', '', 'oleg'), game: null })).toBe('Webcassonne')
  })
})
