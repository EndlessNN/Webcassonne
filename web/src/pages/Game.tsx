import { useEffect, useState } from 'react'
import { getTiles } from '../api/client'
import type { ClientMessage, GameView, PlayerView, Rotation, RoomView, TileType } from '../api/types'
import { PLAYER_COLORS } from '../game/colors'
import { highlightedCells } from '../game/highlight'
import { meepleTargets } from '../game/meeple'
import { nextRotation } from '../game/rotation'
import { scoreHintLines, tabTitle, winnerBanner, winnerNames } from '../game/screen'
import Board from './Board'
import TileShape from './TileShape'

const HINT_MS = 5000 // підказка про очки (US-20): 5 с або до наступного ходу

interface Props {
  room: RoomView
  game: GameView
  send: (m: ClientMessage) => void
  error: string | null
}

// Екран партії: US-06…US-23. Усе, що вирішує правила, приходить із сервера (legalPlacements, deckCount, score…).
export default function Game({ room, game, send, error }: Props) {
  const [catalog, setCatalog] = useState<Map<string, TileType> | null>(null)
  const [catalogError, setCatalogError] = useState<string | null>(null)
  // Обертання — локальна дія (US-10); для нового ходу тайл знову в початковій орієнтації.
  const [turnRotation, setTurnRotation] = useState<{ turn: number; rotation: Rotation }>({ turn: 0, rotation: 0 })
  const rotation: Rotation = turnRotation.turn === game.turnNumber ? turnRotation.rotation : 0
  // US-13: клітинка свого place_tile у цьому ході — room_state не каже, який тайл щойно покладено.
  const [placed, setPlaced] = useState<{ turn: number; x: number; y: number } | null>(null)
  // US-20: номер ходу, підказка якого вже відпрацювала свої 5 с. Підказка прив'язана до turnNumber, тож наступний
  // знімок того самого ходу (після place_tile) з тими самими lastTurnScores не показує її вдруге.
  const [hintExpiredTurn, setHintExpiredTurn] = useState(0)

  useEffect(() => {
    getTiles()
      .then((r) => setCatalog(new Map(r.tiles.map((t) => [t.id, t]))))
      .catch((e: unknown) => setCatalogError(e instanceof Error ? e.message : 'Не вдалося завантажити тайли'))
  }, [])

  const playing = room.status === 'PLAYING'
  const myTurn = playing && game.currentPlayerId === room.youPlayerId
  const canRotate = myTurn && game.phase === 'PLACE_TILE'
  const hintLines = playing && hintExpiredTurn !== game.turnNumber ? scoreHintLines(game.lastTurnScores, room.players) : []
  const showHint = hintLines.length > 0
  const title = tabTitle(room)

  useEffect(() => {
    if (!showHint) return
    const turn = game.turnNumber
    const id = setTimeout(() => setHintExpiredTurn(turn), HINT_MS)
    return () => clearTimeout(id) // новий хід — новий таймер; стара підказка зникає разом зі зміною turnNumber
  }, [showHint, game.turnNumber])

  // US-07: черга ходу видна з фонової вкладки.
  useEffect(() => {
    document.title = title
  }, [title])
  useEffect(
    () => () => {
      document.title = 'Webcassonne'
    },
    [],
  )

  useEffect(() => {
    if (!canRotate) return
    const onKey = (e: KeyboardEvent) => {
      if ((e.key === 'r' || e.key === 'R' || e.key === 'к' || e.key === 'К') && !(e.target instanceof HTMLInputElement)) {
        setTurnRotation((prev) => ({
          turn: game.turnNumber,
          rotation: nextRotation(prev.turn === game.turnNumber ? prev.rotation : 0),
        }))
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [canRotate, game.turnNumber])

  if (catalogError) return <p className="fail">{catalogError}</p>
  if (!catalog) return <p>Завантаження тайлів…</p>

  const players = [...room.players].sort((a, b) => (a.seat ?? 0) - (b.seat ?? 0))
  const byId = new Map(room.players.map((p) => [p.id, p]))
  const current = byId.get(game.currentPlayerId)
  const currentType = game.currentTile ? catalog.get(game.currentTile.tileTypeId) : undefined
  const highlighted = playing ? highlightedCells(game, room.youPlayerId, rotation) : []
  const targets = playing
    ? meepleTargets(game, room.youPlayerId, placed?.turn === game.turnNumber ? { x: placed.x, y: placed.y } : null)
    : null
  const colorOf = (p: PlayerView | undefined) => (p?.color ? PLAYER_COLORS[p.color] : '#888')

  function rotate() {
    setTurnRotation({ turn: game.turnNumber, rotation: nextRotation(rotation) })
  }

  return (
    <div className="game">
      <div className="board-wrap">
        <Board
          tiles={game.tiles}
          meeples={game.meeples}
          catalog={catalog}
          meepleColor={(id) => colorOf(byId.get(id))}
          highlighted={highlighted}
          ghost={canRotate && currentType ? { type: currentType, rotation } : null}
          onCellClick={
            canRotate
              ? ({ x, y }) => {
                  setPlaced({ turn: game.turnNumber, x, y })
                  send({ type: 'place_tile', x, y, rotation })
                }
              : null
          }
          meepleTargets={targets}
          meepleColorOfYou={colorOf(byId.get(room.youPlayerId))}
          onSegmentClick={(segment) => send({ type: 'place_meeple', segment })}
        />
        <p className="hint">Перетягуйте поле мишею, щоб побачити інші частини карти.</p>
      </div>

      <aside className="panel">
        {room.status === 'ABANDONED' && (
          <section className="banner banner-fail" role="status">
            <p className="banner-title">Партію перервано</p>
            <a className="button" href="/">
              Нова кімната
            </a>
          </section>
        )}

        {room.status === 'FINISHED' && (
          <>
            <section className="banner" role="status">
              <p className="banner-title">Партію завершено</p>
              {game.finalScores && (
                <p className="banner-winner">{winnerBanner(winnerNames(game.finalScores, room.players))}</p>
              )}
            </section>
            {game.finalScores && (
              <table className="players final">
                <thead>
                  <tr>
                    <th>Гравець</th>
                    <th>Дороги</th>
                    <th>Міста</th>
                    <th>Монастирі</th>
                    <th>Поля</th>
                    <th>Разом</th>
                  </tr>
                </thead>
                <tbody>
                  {game.finalScores.map((f) => (
                    <tr key={f.playerId} className={f.winner ? 'current' : undefined}>
                      <td>
                        {byId.get(f.playerId)?.nickname}
                        {f.winner && ' 🏆'}
                      </td>
                      <td>{f.road}</td>
                      <td>{f.city}</td>
                      <td>{f.monastery}</td>
                      <td>{f.field}</td>
                      <td>{f.total}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
            <a className="button new-room" href="/">
              Нова кімната
            </a>
          </>
        )}

        {showHint && (
          <div className="score-hint" role="status" data-testid="score-hint">
            {hintLines.map((line, i) => (
              <p key={i}>{line}</p>
            ))}
          </div>
        )}
        {playing && (
          <p className="turn">
            {myTurn ? (
              'Ваш хід'
            ) : (
              <>
                Хід: <span style={{ color: colorOf(current) }}>{current?.nickname}</span>
              </>
            )}
          </p>
        )}

        {playing && game.discardedTiles.length > 0 && <p className="note">Тайл неможливо покласти, береться новий</p>}

        {playing && currentType && game.phase === 'PLACE_TILE' && (
          <section>
            <h3>Поточний тайл</h3>
            <svg className="current-tile" data-testid="current-tile" viewBox="0 0 100 100">
              <g transform={`rotate(${myTurn ? rotation : 0} 50 50)`}>
                <TileShape type={currentType} />
              </g>
            </svg>
            {canRotate && (
              <div>
                <button onClick={rotate}>Повернути</button> <span className="hint">або клавіша R</span>
              </div>
            )}
          </section>
        )}

        {myTurn && game.phase === 'PLACE_MEEPLE' && (
          <section>
            <p>{targets ? 'Тайл покладено. Оберіть місце для міпла на тайлі.' : 'Тайл покладено. Міпла поставити нікуди.'}</p>
            <button onClick={() => send({ type: 'skip_meeple' })}>Без міпла</button>
          </section>
        )}

        <p>У стопці: {game.deckCount}</p>

        <table className="players">
          <thead>
            <tr>
              <th>#</th>
              <th>Гравець</th>
              <th>Міпли</th>
              <th>Очки</th>
            </tr>
          </thead>
          <tbody>
            {players.map((p) => (
              <tr key={p.id} className={playing && p.id === game.currentPlayerId ? 'current' : undefined}>
                <td>{(p.seat ?? 0) + 1}</td>
                <td>
                  <span className="swatch" style={{ background: colorOf(p) }} />
                  {p.nickname}
                  {p.id === room.youPlayerId && ' (ви)'}
                </td>
                <td>{p.meeplesInSupply}</td>
                <td>{p.score}</td>
              </tr>
            ))}
          </tbody>
        </table>

        {error && <p className="fail">{error}</p>}
      </aside>
    </div>
  )
}
