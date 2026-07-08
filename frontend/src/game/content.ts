/**
 * 游戏阶段内容 — 复制自 noname library/element/content.js
 * 
 * 保留：phase, phaseZhunbei, phaseJudge, phaseDraw, phaseUse, phaseDiscard, phaseJieshu, chooseToUse
 * 删除：所有技能触发（trigger），所有 UI 交互（game.pause/create.dialog等）
 */

import { createEvent, getCurrentEvent, runAsEvent } from './event'
import { GamePlayer } from './player'

// ==================== phase（复制自 noname content.js L3635-3852） ====================
// noname: step 0-12，我们简化为 async 版本
export async function phaseContent(event: any, player: GamePlayer) {
  // noname step 0: trigger("phaseBefore") — 暂无武将，跳过
  // noname step 1: 轮数检测 + roundStart — 简化
  // noname step 2: trigger("phaseBeforeStart") — 跳过
  // noname step 3: trigger("phaseBeforeEnd") — 跳过
  // noname step 4: 翻面检测 — 简化
  if (player.turnedOver) {
    player.turnedOver = false
    event.finish()
    return
  }
  // noname step 5: 更新当前回合角色
  console.log(`${player.name} 的回合开始`)
  player.shaUsed = false
  player.jiuUsed = false

  // noname step 6: trigger("phaseBeginStart") — 跳过
  // noname step 7: trigger("phaseBegin") — 跳过

  // noname step 8-11: 阶段循环
  const phaseList = ['phaseZhunbei', 'phaseJudge', 'phaseDraw', 'phaseUse', 'phaseDiscard', 'phaseJieshu']
  let num = 0
  while (num < phaseList.length) {
    const phaseName = phaseList[num]
    if (player.hp <= 0) break

    // noname step 9: 执行当前阶段
    const next = createEvent(phaseName)
    next.player = player
    next.setContent(async (ev) => {
      await phaseContentMap[phaseName](ev, player)
    })
    await next.start()

    // noname step 10: phaseUse 后清理
    // noname step 11: num++
    num++
  }

  // noname step 11 else: trigger("phaseEnd") — 跳过
  // noname step 12: trigger("phaseAfter") — 跳过
  event.finish()
}

// ==================== 各阶段内容 ====================

const phaseContentMap: Record<string, (event: any, player: GamePlayer) => Promise<void>> = {
  // noname: phaseZhunbei (L3830左右，非官方扩展，基础规则里准备阶段几乎为空)
  phaseZhunbei: async (_event, player) => {
    console.log(`${player.name} 进入了准备阶段`)
    // 暂无武将技能
  },

  // noname: phaseJudge (L3890-3943，后进先出判定)
  phaseJudge: async (_event, player) => {
    console.log(`${player.name} 进入了判定阶段`)
    // noname: 从后往前判定
    for (let i = player.judgeArea.length - 1; i >= 0; i--) {
      const card = player.judgeArea[i]
      const judgeCard = player.game.drawCard()
      if (!judgeCard) break
      console.log(`[判定] ${player.name} 的 ${card.name} 判定为 ${judgeCard.suit}${judgeCard.number}`)
      player.game.discardPile.push(judgeCard)
      player.judgeArea.splice(i, 1)
      player.game.discardPile.push(card)
    }
  },

  // noname: phaseDraw (L3948-3976)
  phaseDraw: async (_event, player) => {
    console.log(`${player.name} 进入了摸牌阶段`)
    // noname: trigger("phaseDrawBegin1/2") — 暂无技能
    const cards = player.game.drawCards(2)
    player.handCards.push(...cards)
    console.log(`${player.name} 摸了 ${cards.length} 张牌`)
  },

  // noname: phaseUse (L3977-4024)
  phaseUse: async (event, player) => {
    // noname step 0-2: stat重置 + trigger — 暂无武将
    // noname step 3: chooseToUse
    console.log(`${player.name} 进入了出牌阶段`)

    // noname: event.goto(3) 循环 — 只要 chooseToUse 返回 true 就继续
    while (true) {
      const next = player.chooseToUse()
      next.set('type', 'phase')
      await next.start()

      // noname step 4: if result.bool → goto(3)
      if (!next.result?.bool) break
    }

    // noname step 5: trigger("phaseUseEnd") — 跳过
    // noname step 6: trigger("phaseUseAfter") — 跳过
  },

  // noname: phaseDiscard (L4025-4042)
  phaseDiscard: async (event, player) => {
    console.log(`${player.name} 进入了弃牌阶段`)
    const needsDiscard = Math.max(0, player.handCards.length - player.hp)
    // noname: trigger("phaseDiscard") — 暂无技能
    if (needsDiscard <= 0) return

    // 等待弃牌选择（人类或 AI）
    await player.waitForDiscard(needsDiscard)
  },

  // noname: phaseJieshu (L4043-4046)
  phaseJieshu: async (_event, player) => {
    console.log(`${player.name} 进入了结束阶段`)
    // noname: trigger("phaseJieshu") — 暂无技能
  },
}
