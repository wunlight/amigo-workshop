export type ToastSeverity = 'success' | 'info' | 'warn' | 'error'

export interface ToastMessage {
  id: string
  severity: ToastSeverity
  summary: string
  detail?: string
  life?: number
}

interface ToastState {
  messages: ToastMessage[]
}

interface ToastOptions {
  severity?: ToastSeverity
  summary: string
  detail?: string
  life?: number
}

export const useToastStore = defineStore('toast', {
  state: (): ToastState => ({
    messages: [],
  }),

  actions: {
    add(options: ToastOptions) {
      const id = crypto.randomUUID()

      const message: ToastMessage = {
        id,
        severity: options.severity ?? 'info',
        summary: options.summary,
        detail: options.detail,
        life: options.life ?? 3000,
      }

      this.messages.push(message)

      if (message.life && message.life > 0) {
        setTimeout(() => {
          this.remove(id)
        }, message.life)
      }

      return id
    },

    remove(id: string) {
      const index = this.messages.findIndex((item) => item.id === id)

      if (index !== -1) {
        this.messages.splice(index, 1)
      }
    },

    clear() {
      this.messages = []
    },
  },
})
