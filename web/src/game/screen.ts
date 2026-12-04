import type { FeatureType, FinalScore, PlacedTileView, PlayerView, RoomView, ScoreAward } from '../api/types'

// Екран партії (spec game-screen): тексти й вибір даних зі знімка сервера. Без React і без часу.

const APP = 'Webcassonne'

const CATEGORY: Record<FeatureType, string> = { ROAD: 'дорога', CITY: 'місто', MONASTERY: 'монастир', FIELD: 'поле' }

// US-15: останній покладений тайл — останній елемент game.tiles (docs/api.md); стартовий тайл сам не виділяється.
export function lastTile(tiles: PlacedTileView[]): PlacedTileView | null {
  return tiles.length > 1 ? tiles[tiles.length - 1] : null
}

// US-20: рядки підказки «+4 Олег — місто» з game.lastTurnScores у порядку сервера.
export function scoreHintLines(awards: ScoreAward[], players: PlayerView[]): string[] {
  const names = new Map(players.map((p) => [p.id, p.nickname]))
  return awards.map((a) => `+${a.points} ${names.get(a.playerId) ?? '?'} — ${CATEGORY[a.category]}`)
}

// US-23: нікнейми переможців за порядком finalScores (при нічиї — усі лідери).
export function winnerNames(finalScores: FinalScore[], players: PlayerView[]): string[] {
  const names = new Map(players.map((p) => [p.id, p.nickname]))
  return finalScores.filter((f) => f.winner).map((f) => names.get(f.playerId) ?? '?')
}

export function winnerBanner(names: string[]): string {
  return `${names.length > 1 ? 'Переможці' : 'Переможець'}: ${names.join(', ')}`
}

// US-07: заголовок вкладки, щоб чергу ходу було видно з фонової вкладки.
export function tabTitle(room: RoomView): string {
  const myTurn = room.status === 'PLAYING' && room.game?.currentPlayerId === room.youPlayerId
  return myTurn ? `Ваш хід — ${APP}` : APP
}
