interface State {
  id: string | null
  username: string | null
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    id: null,
    username: null
  }),

  getters: {
    isLoggedIn: (state) => Boolean(state.id)
  },

  actions: {
    setState(id: string, username: string) {
      this.id = id
      this.username = username
    },

    clearState() {
      this.id = null
      this.username = null
    },
  },
})
