import { create } from 'zustand'
import { createWebSocket } from '@/api/client'
import type { WSMessage } from '@/api/types'

type MessageHandler = (message: WSMessage) => void

interface WebSocketState {
  socket: WebSocket | null
  isConnected: boolean
  environmentId: string | null
  handlers: Map<string, Set<MessageHandler>>
  connect: (envId: string) => void
  disconnect: () => void
  subscribe: (eventType: string, handler: MessageHandler) => () => void
  onMessage: (message: WSMessage) => void
}

export const useWebSocketStore = create<WebSocketState>()((set, get) => ({
  socket: null,
  isConnected: false,
  environmentId: null,
  handlers: new Map(),

  connect: (envId: string) => {
    const { socket, environmentId } = get()

    if (socket && environmentId === envId) return
    if (socket) socket.close()

    const ws = createWebSocket(envId)

    ws.onopen = () => {
      set({ isConnected: true })
    }

    ws.onclose = () => {
      set({ isConnected: false, socket: null })
      setTimeout(() => {
        const { environmentId: currentEnvId } = get()
        if (currentEnvId === envId) {
          get().connect(envId)
        }
      }, 3000)
    }

    ws.onerror = () => {
      ws.close()
    }

    ws.onmessage = (event) => {
      try {
        const message: WSMessage = JSON.parse(event.data)
        get().onMessage(message)
      } catch {
        // ignore malformed messages
      }
    }

    set({ socket: ws, environmentId: envId })
  },

  disconnect: () => {
    const { socket } = get()
    if (socket) {
      socket.close()
    }
    set({ socket: null, isConnected: false, environmentId: null })
  },

  subscribe: (eventType: string, handler: MessageHandler) => {
    const { handlers } = get()
    if (!handlers.has(eventType)) {
      handlers.set(eventType, new Set())
    }
    handlers.get(eventType)!.add(handler)
    set({ handlers: new Map(handlers) })

    return () => {
      const current = get().handlers
      const typeHandlers = current.get(eventType)
      if (typeHandlers) {
        typeHandlers.delete(handler)
        if (typeHandlers.size === 0) {
          current.delete(eventType)
        }
        set({ handlers: new Map(current) })
      }
    }
  },

  onMessage: (message: WSMessage) => {
    const { handlers } = get()

    const typeHandlers = handlers.get(message.type)
    if (typeHandlers) {
      typeHandlers.forEach((handler) => handler(message))
    }

    const wildcardHandlers = handlers.get('*')
    if (wildcardHandlers) {
      wildcardHandlers.forEach((handler) => handler(message))
    }
  },
}))
