interface State {
  id: string | null
  username: string | null
  status: 'unknown' | 'authenticated' | 'unauthenticated'
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    id: null,
    username: null,
    status: 'unknown',
  }),

  getters: {
    isAuthenticated: (state) => state.status === 'authenticated',
    isUnauthenticated: (state) => state.status === 'unauthenticated',
    isUnknown: (state) => state.status === 'unknown',
  },

  actions: {
    setState(id: string, username: string) {
      this.id = id
      this.username = username
      this.status = 'authenticated'
    },

    clearState() {
      this.id = null
      this.username = null
      this.status = 'unauthenticated'
    },
  },
})
