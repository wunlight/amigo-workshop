
import { useToastStore } from '~/stores/toast.store'

export const useToast = () => {
  const store = useToastStore()

  return {
    add: store.add,

    success: (summary: string, detail?: string, life?: number) =>
      store.add({ severity: 'success', summary, detail, life }),

    info: (summary: string, detail?: string, life?: number) =>
      store.add({ severity: 'info', summary, detail, life }),

    warn: (summary: string, detail?: string, life?: number) =>
      store.add({ severity: 'warn', summary, detail, life }),

    error: (summary: string, detail?: string, life?: number) =>
      store.add({ severity: 'error', summary, detail, life }),

    remove: store.remove,
    clear: store.clear,
  }
}
