import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import apiClient from '../api/client'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || null)
  const role = ref(localStorage.getItem('role') || null)
  const kullaniciId = ref(localStorage.getItem('kullaniciId') || null)

  const isLoggedIn = computed(() => !!token.value)

  async function login(username, password) {
    const loginResponse = await apiClient.post('/login', { username, password })
    token.value = loginResponse.data.token
    localStorage.setItem('token', token.value)

    const meResponse = await apiClient.get('/me')
    role.value = meResponse.data.role
    kullaniciId.value = meResponse.data.kullaniciId
    localStorage.setItem('role', role.value)
    localStorage.setItem('kullaniciId', kullaniciId.value)
  }

  function logout() {
    token.value = null
    role.value = null
    kullaniciId.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('role')
    localStorage.removeItem('kullaniciId')
  }

  return { token, role, kullaniciId, isLoggedIn, login, logout }
})
