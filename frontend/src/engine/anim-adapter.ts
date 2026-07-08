/**
 * anim-adapter.ts - 适配层：把 aiKill 的 CardDef/Player 映射到 yzs 动画系统
 * 
 * 复用 yzs 的 gsap 动画函数，不改 yzs 源码
 */

import gsap from 'gsap'
import { type CardDef } from './card'
import { type Player } from './player'
import { suitColor, suitSymbol } from '../constants/games'
import { equipDisplayName, weaponMetaForKind } from '../constants/yzsWeapons'
import type { YzsCard } from '../types/yuzhousha'

// ============================================================
// 工具函数（翻译自 useYzsPlayAnimation）
// ============================================================

function sleep(ms: number) { return new Promise(r => setTimeout(r, ms)) }

function seatSelector(seat: number): string {
  return `.yzs__hero-card[data-seat="${seat}"], .ddz__seat-anchor[data-seat="${seat}"]`
}

/** CardDef → YzsCard 映射（适配 yzs createFlyCard 所需字段） */
function toYzsCard(card: CardDef): YzsCard {
  return {
    id: card.id,
    kind: card.name as YzsCard['kind'],
    suit: card.suit,
    rank: card.number,
    label: numberLabel(card.number),
    name: cardNameCN(card.name),
  }
}

function numberLabel(n: number): string {
  if (n === 1) return 'A'; if (n === 11) return 'J'; if (n === 12) return 'Q'; if (n === 13) return 'K'
  return String(n)
}
function cardNameCN(name: string): string {
  const map: Record<string, string> = {
    sha: '杀', shan: '闪', tao: '桃', jiu: '酒',
    wuzhong: '无中', guohe: '过河', shunshou: '顺手', juedou: '决斗',
    nanman: '南蛮', wanjian: '万箭', wugu: '五谷', taoyuan: '桃园',
    jiedao: '借刀', wuxie: '无懈',
  }
  return map[name] || name
}

// ============================================================
// 飞牌 DOM 创建（翻译自 createFlyCard / createBackCard）
// ============================================================

function createFlyCard(card: CardDef): HTMLElement {
  const el = document.createElement('div')
  const pip = card.suit ? suitSymbol(card.suit) : ''
  const cn = cardNameCN(card.name)
  const isRed = card.suit === 'H' || card.suit === 'D'
  el.className = `yzs-fly-card yzs-card${isRed ? ' yzs-card--red' : ''}`
  el.innerHTML = `<span class="yzs-card__corner"><span class="yzs-card__label">${numberLabel(card.number)}</span>${
    pip ? `<span class="yzs-card__pip">${pip}</span>` : ''
  }</span><span class="yzs-card__kind">${cn}</span>`
  return el
}

function createBackCard(count?: number): HTMLElement {
  const el = document.createElement('div')
  el.className = 'yzs-fly-card yzs-card yzs-card--back'
  if (count && count > 1) {
    el.innerHTML = `<span class="yzs-card__back-mark">+${count}</span>`
  } else {
    el.innerHTML = '<span class="yzs-card__back-mark">牌</span>'
  }
  return el
}

// ============================================================
// animateDraw: 摸牌（翻译自 animateYzsDrawBatch）
// ============================================================

export async function animateDraw(seat: number, count: number): Promise<void> {
  const drawArea = document.querySelector<HTMLElement>(`.ddz__center-ring, .yzs__center-ring`)
  const toEl = document.querySelector<HTMLElement>(seatSelector(seat))
  if (!drawArea || !toEl || count <= 0) return

  const fromRect = drawArea.getBoundingClientRect()
  const toRect = toEl.getBoundingClientRect()
  const el = createBackCard(count)
  document.body.appendChild(el)

  gsap.set(el, {
    position: 'fixed',
    left: fromRect.left + fromRect.width / 2 - 28,
    top: fromRect.top + fromRect.height / 2 - 40,
    width: 56,
    height: 80,
    zIndex: 9999,
    opacity: 0.9,
    scale: 0.85,
  })

  await new Promise<void>((resolve) => {
    gsap.to(el, {
      left: toRect.left + toRect.width / 2 - 28,
      top: toRect.top + toRect.height * 0.2 - 40,
      scale: 0.92,
      duration: 0.34,
      ease: 'power2.inOut',
      onComplete: () => resolve(),
    })
  })

  await new Promise<void>((resolve) => {
    gsap.to(el, { opacity: 0, y: -10, duration: 0.08, ease: 'power1.out', onComplete: () => resolve() })
  })
  el.remove()
  await sleep(60)
}

// ============================================================
// animatePlay: 出牌（翻译自 animateYzsPlayEvent）
// ============================================================

export async function animatePlay(seat: number, card: CardDef): Promise<void> {
  const fromEl = document.querySelector<HTMLElement>(seatSelector(seat))
  const discardArea = document.querySelector<HTMLElement>(`.ddz__center-stage, .yzs__center-stage`)
  if (!fromEl || !discardArea) return

  const fromRect = fromEl.getBoundingClientRect()
  const toRect = discardArea.getBoundingClientRect()
  const el = createFlyCard(card)
  document.body.appendChild(el)

  gsap.set(el, {
    position: 'fixed',
    left: fromRect.left + fromRect.width / 2 - 32,
    top: fromRect.top + fromRect.height / 2 - 45,
    width: 64,
    height: 90,
    zIndex: 9999,
    opacity: 0.96,
    scale: seat === 0 ? 1 : 0.88,
    rotation: seat === 0 ? 0 : -8,
  })

  await new Promise<void>((resolve) => {
    gsap.to(el, {
      left: toRect.left + toRect.width / 2 - 32,
      top: toRect.top + toRect.height / 2 - 45,
      scale: 0.92,
      rotation: 0,
      duration: 0.3,
      ease: 'power2.out',
      onComplete: () => resolve(),
    })
  })

  el.remove()
  await sleep(70)
}

// ============================================================
// animateDiscard: 弃牌（翻译自 animateYzsDiscardBatch）
// ============================================================

const DISCARD_GAP_X = 16
const DISCARD_GAP_Y = -12

export async function animateDiscard(seat: number, cards: CardDef[]): Promise<void> {
  const fromEl = document.querySelector<HTMLElement>(seatSelector(seat))
  const playArea = document.querySelector<HTMLElement>(`.ddz__center-stage, .yzs__center-stage`)
  if (!fromEl || !playArea || cards.length === 0) return

  const fromRect = fromEl.getBoundingClientRect()
  const toRect = playArea.getBoundingClientRect()

  const anims = cards.map(async (card, index) => {
    const el = createFlyCard(card)
    document.body.appendChild(el)

    const centerOffset = ((cards.length - 1) * DISCARD_GAP_X) / 2
    const offsetX = index * DISCARD_GAP_X - centerOffset
    const offsetY = index * DISCARD_GAP_Y

    gsap.set(el, {
      position: 'fixed',
      left: fromRect.left + fromRect.width / 2 - 32,
      top: fromRect.top + fromRect.height / 2 - 45,
      width: 64,
      height: 90,
      zIndex: 9999 + index,
      opacity: 0.96,
      scale: seat === 0 ? 1 : 0.86,
      rotation: seat === 0 ? 0 : -6,
    })

    await new Promise<void>((resolve) => {
      gsap.to(el, {
        left: toRect.left + toRect.width / 2 - 32 + offsetX,
        top: toRect.top + toRect.height / 2 - 45 + offsetY,
        scale: 1,
        rotation: index * 3 - (cards.length - 1) * 1.5,
        duration: 0.34,
        ease: 'power2.out',
        onComplete: () => resolve(),
      })
    })

    el.remove()
  })

  await Promise.all(anims)
  await sleep(80)
}

// ============================================================
// animateTakeCard: 获得牌（翻译自 animateYzsTakeCard）
// ============================================================

export async function animateTakeCard(fromSeat: number, toSeat: number, card: CardDef): Promise<void> {
  const fromEl = document.querySelector<HTMLElement>(seatSelector(fromSeat))
  const toEl = document.querySelector<HTMLElement>(seatSelector(toSeat))
  if (!fromEl || !toEl) return

  const fromRect = fromEl.getBoundingClientRect()
  const toRect = toEl.getBoundingClientRect()
  const el = createFlyCard(card)
  document.body.appendChild(el)

  gsap.set(el, {
    position: 'fixed',
    left: fromRect.left + fromRect.width / 2 - 32,
    top: fromRect.top + fromRect.height / 2 - 45,
    width: 64,
    height: 90,
    zIndex: 9999,
    opacity: 0.96,
    scale: 0.88,
    rotation: -8,
  })

  await new Promise<void>((resolve) => {
    gsap.to(el, {
      left: toRect.left + toRect.width / 2 - 32,
      top: toRect.top + toRect.height / 2 - 45,
      scale: 0.8,
      rotation: 0,
      opacity: 0.6,
      duration: 0.4,
      ease: 'power2.in',
      onComplete: () => resolve(),
    })
  })

  el.remove()
  await sleep(70)
}

// ============================================================
// animateShaFly: 杀飞线（翻译自 animateYzsShaFlyBolt）
// ============================================================

const SHA_BOLT_LENGTH = 216
const SHA_BOLT_HEIGHT = 2

export async function animateShaFly(sourceSeat: number, targetSeat: number): Promise<void> {
  const fromEl = document.querySelector<HTMLElement>(seatSelector(sourceSeat))
  const toEl = document.querySelector<HTMLElement>(seatSelector(targetSeat))
  if (!fromEl || !toEl) return

  const fromRect = fromEl.getBoundingClientRect()
  const toRect = toEl.getBoundingClientRect()
  const x1 = fromRect.left + fromRect.width / 2
  const y1 = fromRect.top + fromRect.height / 2
  const x2 = toRect.left + toRect.width / 2
  const y2 = toRect.top + toRect.height / 2

  const dx = x2 - x1
  const dy = y2 - y1
  const dist = Math.hypot(dx, dy)
  if (dist < 12) return

  const ux = dx / dist
  const uy = dy / dist
  const angle = (Math.atan2(dy, dx) * 180) / Math.PI
  const boltLen = Math.min(SHA_BOLT_LENGTH, dist)
  const travel = Math.max(0, dist - boltLen)
  const startX = x1
  const startY = y1
  const endX = x1 + ux * travel
  const endY = y1 + uy * travel

  const bolt = document.createElement('div')
  bolt.className = 'yzs-fly-bolt yzs-fly-bolt--dash'
  bolt.style.background = 'linear-gradient(90deg, transparent, #ef4444 30%, #f87171 70%, transparent)'
  document.body.appendChild(bolt)

  gsap.set(bolt, {
    position: 'fixed',
    left: 0, top: 0,
    width: boltLen, height: SHA_BOLT_HEIGHT,
    x: startX, y: startY - SHA_BOLT_HEIGHT / 2,
    rotation: angle, transformOrigin: '0px 50%',
    opacity: 1, zIndex: 9998, pointerEvents: 'none',
  })

  await new Promise<void>((resolve) => {
    gsap.to(bolt, {
      x: endX, y: endY - SHA_BOLT_HEIGHT / 2,
      duration: 0.38, ease: 'power2.in',
      onComplete: () => resolve(),
    })
  })

  await new Promise<void>((resolve) => {
    gsap.to(bolt, {
      opacity: 0, scale: 0.55,
      duration: 0.12, ease: 'power1.in',
      onComplete: () => { bolt.remove(); resolve() },
    })
  })

  await sleep(40)
}

// ============================================================
// animateHit: 受击（翻译自 animateYzsHitSlash）
// ============================================================

export async function animateHit(seat: number): Promise<void> {
  const targetEl = document.querySelector<HTMLElement>(seatSelector(seat))
  if (!targetEl) return

  const rect = targetEl.getBoundingClientRect()
  const w = rect.width
  const h = rect.height
  const x1 = rect.left + w * 0.85
  const y1 = rect.top + h * 0.15
  const x2 = rect.left + w * 0.15
  const y2 = rect.top + h * 0.85

  const dx = x2 - x1
  const dy = y2 - y1
  const dist = Math.hypot(dx, dy)
  if (dist < 20) return

  const angle = (Math.atan2(dy, dx) * 180) / Math.PI
  const slashLen = dist * 0.7
  const travel = dist - slashLen
  const ux = dx / dist
  const uy = dy / dist

  const bolt = document.createElement('div')
  bolt.className = 'yzs-fly-bolt yzs-fly-bolt--hit'
  bolt.style.background = 'linear-gradient(90deg, transparent, #dc2626 20%, #f87171 80%, transparent)'
  document.body.appendChild(bolt)

  gsap.set(bolt, {
    position: 'fixed', left: 0, top: 0,
    width: slashLen, height: 2,
    x: x1, y: y1,
    rotation: angle, transformOrigin: '0px 50%',
    opacity: 1, zIndex: 9998, pointerEvents: 'none',
  })

  await new Promise<void>((resolve) => {
    gsap.to(bolt, {
      x: x1 + ux * travel, y: y1 + uy * travel,
      duration: 0.22, ease: 'power2.in',
      onComplete: () => resolve(),
    })
  })

  await new Promise<void>((resolve) => {
    gsap.to(bolt, {
      opacity: 0, duration: 0.1,
      onComplete: () => { bolt.remove(); resolve() },
    })
  })
}
