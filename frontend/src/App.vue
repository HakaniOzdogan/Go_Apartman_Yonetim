<script setup>
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from './stores/auth'
import Toast from 'primevue/toast'
import ConfirmDialog from 'primevue/confirmdialog'
import Button from 'primevue/button'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

function handleLogout() {
  authStore.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <Toast />
  <ConfirmDialog />

  <nav v-if="authStore.isLoggedIn && route.name !== 'login'" class="navbar">
    <router-link to="/">Ana Sayfa</router-link>
    <router-link v-if="authStore.role === 'yonetici'" to="/daireler">Daireler</router-link>
    <router-link to="/aidatlar">Aidatlar</router-link>
    <router-link to="/talepler">Talepler</router-link>
    <router-link to="/duyurular">Duyurular</router-link>
    <span class="spacer"></span>
    <span class="role-badge">{{ authStore.role }}</span>
    <Button label="Çıkış" size="small" severity="secondary" @click="handleLogout" />
  </nav>

  <main class="page">
    <router-view />
  </main>
</template>

<style scoped>
.navbar {
  display: flex;
  align-items: center;
  gap: 1.25rem;
  padding: 0.75rem 1.5rem;
  border-bottom: 1px solid #e5e4e7;
}
.navbar a {
  color: inherit;
  text-decoration: none;
}
.navbar a.router-link-active {
  font-weight: 600;
}
.spacer {
  flex: 1;
}
.role-badge {
  font-size: 0.85rem;
  color: #6b6375;
  text-transform: capitalize;
}
.page {
  padding: 1.5rem;
}
</style>
