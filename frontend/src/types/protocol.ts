// WebSocket 消息协议类型

/** 服务端 → 客户端消息 */
export interface ServerMsg {
  type: string
  data: any
}

/** 客户端 → 服务端消息 */
export interface ClientMsg {
  type: string
  room_id?: string
  data?: any
}
