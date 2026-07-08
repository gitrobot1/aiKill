/**
 * content.ts - 移植自 noname/library/element/content.js
 * 
 * 严格对照 noname 源码翻译:
 * - phase(): content.js 3638-3852
 * - phaseZhunbei: content.js 3886-3889
 * - phaseJudge: content.js 3890-3944
 * - phaseDraw: content.js 3948-3976
 * - phaseUse: content.js 3977-4024
 * - phaseDiscard: content.js 4025-4042
 * - phaseJieshu: content.js 4043-4046
 * - chooseToUse: content.js 4047+（简化版）
 */

import { type GameEvent, createEvent } from './event'
import { type CardDef } from './card'
import { type Player } from './player'

// ============================================================
// 阶段列表（noname content.js 3644）
// ============================================================

export const PHASE_LIST = [
  'phaseZhunbei',
  'phaseJudge',
  'phaseDraw',
  'phaseUse',
  'phaseDiscard',
  'phaseJieshu',
]

// ============================================================
// phase() — noname content.js 3638-3852
// ============================================================

export function phaseContent(player: Player, game: any): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname step 0: trigger("phaseBefore") — 暂无技能，跳过
    // noname step 1: 轮数检测 + roundStart — 简化

    // noname step 2: trigger("phaseBeforeStart") — 跳过
    // noname step 3: trigger("phaseBeforeEnd") — 跳过

    // noname step 4: 翻面检测
    if (player.state.turnedOver) {
      player.state.turnedOver = false
      event.finish()
      return
    }

    // noname step 5: 更新当前回合角色
    player.state.shaUsed = false
    player.state.drunk = false

    // noname step 6: trigger("phaseBeginStart") — 跳过
    // noname step 7: trigger("phaseBegin") — 跳过

    // noname step 8-11: 阶段循环
    let num = 0
    while (num < PHASE_LIST.length) {
      if (!player.state.alive) break

      const phaseName = PHASE_LIST[num]

      // noname step 8: phaseChange trigger — 跳过

      // noname step 9: 执行当前阶段
      const phaseEvent = createEvent(phaseName)
      phaseEvent.player = player
      phaseEvent.setContent(getPhaseContent(phaseName, player, game))
      await phaseEvent.start()

      // noname step 10: phaseUse 后清理 — 跳过（暂无无懈UI）

      // noname step 11: num++
      num++
    }

    // noname step 11 else: trigger("phaseEnd") — 跳过
    // noname step 12: trigger("phaseAfter") — 跳过
    event.finish()
  }
}

function getPhaseContent(phaseName: string, player: Player, game: any): (event: GameEvent) => Promise<void> {
  switch (phaseName) {
    case 'phaseZhunbei': return phaseZhunbeiContent(player)
    case 'phaseJudge':   return phaseJudgeContent(player)
    case 'phaseDraw':    return phaseDrawContent(player, game)
    case 'phaseUse':     return phaseUseContent(player, game)
    case 'phaseDiscard': return phaseDiscardContent(player, game)
    case 'phaseJieshu':  return phaseJieshuContent(player)
    default: return async (ev) => { ev.finish() }
  }
}

// ============================================================
// phaseZhunbei — noname content.js 3886-3889
// ============================================================

function phaseZhunbeiContent(player: Player): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname: trigger("phaseZhunbei") — 暂无技能
    event.finish()
  }
}

// ============================================================
// phaseJudge — noname content.js 3890-3944
// ============================================================

function phaseJudgeContent(player: Player): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname step 0: 获取判定区牌
    if (player.state.judgeArea.length === 0) {
      event.finish()
      return
    }

    // noname: 从后往前判定（后进先出）
    // 暂无延时锦囊，跳过
    event.finish()
  }
}

// ============================================================
// phaseDraw — noname content.js 3948-3976
// ============================================================

function phaseDrawContent(player: Player, game: any): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname: trigger("phaseDrawBegin1") — 跳过
    // noname: trigger("phaseDrawBegin2") — 跳过

    // noname: 摸 2 张牌
    const drawn = game.cardPile.draw(2)
    player.state.handCards.push(...drawn)
    game.onStateChange?.()

    // 摸牌动画（先更新数据再播动画，确保牌数正确）
    if (game.onDrawAnim) await game.onDrawAnim(player, 2)

    event.finish()
  }
}

// ============================================================
// phaseUse — noname content.js 3977-4024
// ============================================================

function phaseUseContent(player: Player, game: any): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname step 0: 重置技能/卡牌使用次数 — 暂无技能，跳过
    // noname step 1: trigger("phaseUseBefore") — 跳过
    // noname step 2: trigger("phaseUseBegin") — 跳过

    // noname step 3: chooseToUse 循环
    while (player.state.alive) {
      // noname: player.chooseToUse()
      const chooseEvent = createEvent('chooseToUse')
      chooseEvent.player = player
      chooseEvent.setContent(chooseToUseContent(player, game))
      await chooseEvent.start()

      // noname step 4: if result.bool → goto(3)
      if (!chooseEvent.result?.bool) break
    }

    // noname step 5: trigger("phaseUseEnd") — 跳过
    // noname step 6: trigger("phaseUseAfter") — 跳过
    event.finish()
  }
}

// ============================================================
// chooseToUse — noname content.js 4047+
// 核心：人类玩家 game.pause() 等待，AI 自动选牌
// ============================================================

function chooseToUseContent(player: Player, game: any): (event: GameEvent) => Promise<void> {
  return async (event) => {
    if (player.state.isAI) {
      // ===== AI 分支（noname: ai.basic.chooseCard → chooseTarget）=====
      const opponent = game.players.find((p: Player) => p.state.alive && p !== player)

      // 优先出杀
      const sha = player.state.handCards.find(c => c.name === 'sha')
      if (sha && !player.state.shaUsed && opponent) {
        await game._useCard(player, sha, opponent)
        game.onStateChange?.()
        await new Promise(r => setTimeout(r, 500))
        event.result = { bool: true }; event.finish(); return
      }
      // 桃
      const tao = player.state.handCards.find(c => c.name === 'tao')
      if (tao && player.state.hp < player.state.maxHp) {
        await game._useCard(player, tao, player)
        game.onStateChange?.()
        await new Promise(r => setTimeout(r, 500))
        event.result = { bool: true }; event.finish(); return
      }
      // 锦囊：无中/过河/顺手/决斗/南蛮/万箭/桃园
      const trickOrder = ['wuzhong', 'shunshou', 'guohe', 'juedou', 'nanman', 'wanjian', 'taoyuan']
      for (const trickName of trickOrder) {
        const trick = player.state.handCards.find(c => c.name === trickName)
        if (trick && opponent) {
          await game._useCard(player, trick, opponent)
          game.onStateChange?.()
          await new Promise(r => setTimeout(r, 500))
          event.result = { bool: true }; event.finish(); return
        }
      }
      event.result = { bool: false }
      event.finish()
    } else {
      // ===== 人类分支 =====
      // noname: 设置 UI → game.pause() 等待用户操作 → game.resume() 后继续
      // 我们: 用 Promise 等待 humanPlayCard/humanEndPlay
      const acted = await game._humanWaitPlayCard(player)
      event.result = { bool: acted }
      event.finish()
    }
  }
}

// ============================================================
// phaseDiscard — noname content.js 4025-4042
// ============================================================

function phaseDiscardContent(player: Player, game: any): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname step 0: 计算需弃牌数
    const need = Math.max(0, player.state.handCards.length - player.state.hp)

    // noname: trigger("phaseDiscard") — 跳过
    if (need <= 0) {
      event.finish()
      return
    }

    // noname step 1: chooseToDiscard
    if (player.state.isAI) {
      // AI 弃末尾的牌
      const toDiscard = player.state.handCards.slice(-need)
      if (game.onDiscardAnim) await game.onDiscardAnim(player, toDiscard)
      game.discardCards(player, toDiscard)
    } else {
      // 人类等待弃牌
      await game._humanWaitDiscard(player, need)
    }

    event.finish()
  }
}

// ============================================================
// phaseJieshu — noname content.js 4043-4046
// ============================================================

function phaseJieshuContent(player: Player): (event: GameEvent) => Promise<void> {
  return async (event) => {
    // noname: trigger("phaseJieshu") — 暂无技能
    event.finish()
  }
}
