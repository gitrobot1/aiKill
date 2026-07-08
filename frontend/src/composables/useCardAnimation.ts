/**
 * useCardAnimation — GSAP 卡牌动画封装
 * 参考 yuzhousha useYzsPlayAnimation.ts
 */
import gsap from 'gsap'

/** 创建飞牌 DOM 元素并挂载到 body */
function createFlyCard(name: string, suit: string, isRed: boolean): HTMLDivElement {
  const el = document.createElement('div')
  el.className = 'card-fly'
  el.style.cssText = `
    position: fixed; z-index: 1000; pointer-events: none;
    width: 56px; height: 78px; border-radius: 8px;
    background: #fff; border: 2px solid ${isRed ? '#dc2626' : '#0f172a'};
    color: ${isRed ? '#dc2626' : '#0f172a'};
    display: flex; flex-direction: column; align-items: center;
    justify-content: center; font-weight: 700;
    box-shadow: 0 4px 12px rgba(0,0,0,0.25);
  `
  el.innerHTML = `<span style="font-size:10px">${suit}</span><span style="font-size:12px">${name}</span>`
  document.body.appendChild(el)
  return el
}

/**
 * 出牌飞行动画：从手牌区飞向桌面中央
 */
export function animateCardPlay(
  fromRect: DOMRect,
  toRect: DOMRect,
  cardName: string,
  cardSuit: string,
  isRed: boolean,
  onComplete?: () => void,
) {
  const el = createFlyCard(cardName, cardSuit, isRed)

  gsap.set(el, {
    left: fromRect.left + fromRect.width / 2 - 28,
    top: fromRect.top + fromRect.height / 2 - 39,
    opacity: 0.95,
    scale: 0.85,
  })

  gsap.to(el, {
    left: toRect.left + toRect.width / 2 - 28,
    top: toRect.top + toRect.height / 2 - 39,
    scale: 1.0,
    duration: 0.35,
    ease: 'power2.out',
    onComplete: () => {
      gsap.to(el, {
        opacity: 0,
        scale: 0.6,
        duration: 0.15,
        onComplete: () => {
          el.remove()
          onComplete?.()
        },
      })
    },
  })
}

/**
 * 摸牌飞行动画：从牌堆飞向手牌区
 */
export function animateDrawCard(
  fromEl: HTMLElement | null,
  toEl: HTMLElement | null,
  count: number,
  onComplete?: () => void,
) {
  if (!fromEl || !toEl) {
    onComplete?.()
    return
  }

  const fromRect = fromEl.getBoundingClientRect()
  const toRect = toEl.getBoundingClientRect()

  const el = document.createElement('div')
  el.style.cssText = `
    position: fixed; z-index: 1000; pointer-events: none;
    width: 48px; height: 66px; border-radius: 6px;
    background: linear-gradient(135deg, #1e3a5f, #2c3e50);
    border: 2px solid #4a6741;
    color: #e0d5c1;
    display: flex; align-items: center; justify-content: center;
    font-size: 14px; font-weight: bold;
    box-shadow: 0 2px 8px rgba(0,0,0,0.3);
  `
  el.textContent = count > 1 ? `+${count}` : '牌'
  document.body.appendChild(el)

  gsap.set(el, {
    left: fromRect.left + fromRect.width / 2 - 24,
    top: fromRect.top,
  })

  gsap.to(el, {
    left: toRect.left + toRect.width / 2 - 24,
    top: toRect.top,
    duration: 0.28,
    ease: 'power2.inOut',
    onComplete: () => {
      gsap.to(el, {
        opacity: 0,
        y: -8,
        duration: 0.08,
        onComplete: () => {
          el.remove()
          onComplete?.()
        },
      })
    },
  })
}

/**
 * 受击震动动画（绑定到 DOM 元素）
 */
export function animateSeatHit(el: HTMLElement) {
  gsap.fromTo(el,
    { scale: 1 },
    {
      scale: 1.04,
      duration: 0.08,
      repeat: 3,
      yoyo: true,
      ease: 'power1.inOut',
      onComplete: () => {
        gsap.set(el, { scale: 1 })
      },
    },
  )
}

/**
 * 弃牌扇形飞行动画
 */
export function animateDiscardBatch(
  fromRect: DOMRect,
  centerX: number,
  centerY: number,
  count: number,
  onComplete?: () => void,
) {
  for (let i = 0; i < count; i++) {
    const delay = i * 0.06
    const el = document.createElement('div')
    el.style.cssText = `
      position: fixed; z-index: 1000; pointer-events: none;
      width: 44px; height: 60px; border-radius: 6px;
      background: #fff; border: 1px solid #999;
      box-shadow: 0 2px 6px rgba(0,0,0,0.2);
    `
    document.body.appendChild(el)

    const stackX = centerX + i * 10
    const stackY = centerY - i * 8

    gsap.set(el, {
      left: fromRect.left + fromRect.width / 2 - 22,
      top: fromRect.top + fromRect.height / 2 - 30,
    })

    gsap.to(el, {
      left: stackX,
      top: stackY,
      rotation: i * 4 - (count - 1) * 2,
      duration: 0.3,
      delay,
      ease: 'power2.out',
      onComplete: () => {
        gsap.to(el, {
          opacity: 0,
          duration: 0.15,
          onComplete: () => el.remove(),
        })
        if (i === count - 1) onComplete?.()
      },
    })
  }
}
