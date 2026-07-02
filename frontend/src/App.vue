<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from './stores/auth'
import apiClient from './api/client'
import Toast from 'primevue/toast'
import ConfirmDialog from 'primevue/confirmdialog'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import Password from 'primevue/password'
import Avatar from 'primevue/avatar'
import { useToast } from 'primevue/usetoast'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()
const toast = useToast()

const isSifreDialogVisible = ref(false)
const sifreForm = ref({ eskiSifre: '', yeniSifre: '' })

const navLinks = [
  { to: '/', label: 'Ana Sayfa', icon: 'pi pi-home' },
  { to: '/daireler', label: 'Daireler', icon: 'pi pi-building', adminOnly: true },
  { to: '/aidatlar', label: 'Aidatlar', icon: 'pi pi-wallet' },
  { to: '/talepler', label: 'Talepler', icon: 'pi pi-comments' },
  { to: '/duyurular', label: 'Duyurular', icon: 'pi pi-megaphone' },
  { to: '/kullanicilar', label: 'Kullanıcılar', icon: 'pi pi-users', adminOnly: true },
]

function handleLogout() {
  authStore.logout()
  router.push({ name: 'login' })
}

function openSifreDialog() {
  sifreForm.value = { eskiSifre: '', yeniSifre: '' }
  isSifreDialogVisible.value = true
}

async function sifreDegistir() {
  try {
    await apiClient.patch('/me/sifre', sifreForm.value)
    toast.add({ severity: 'success', summary: 'Şifre değiştirildi', life: 3000 })
    isSifreDialogVisible.value = false
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'Değiştirilemedi', life: 4000 })
  }
}
</script>

<template>
  <Toast />
  <ConfirmDialog />

  <div class="app-shell" :class="{ 'no-nav': !authStore.isLoggedIn || route.name === 'login' }">
    <aside v-if="authStore.isLoggedIn && route.name !== 'login'" class="sidebar">
      <div class="brand">
        <span class="pi pi-building-columns brand-icon"></span>
        <span class="brand-text">Apartman<br />Yönetim</span>
      </div>

      <nav class="nav-links">
        <router-link
          v-for="link in navLinks"
          :key="link.to"
          v-show="!link.adminOnly || authStore.role === 'yonetici'"
          :to="link.to"
          class="nav-link"
        >
          <span :class="link.icon"></span>
          <span>{{ link.label }}</span>
        </router-link>
      </nav>

      <div class="sidebar-footer">
        <div class="user-chip">
          <Avatar :label="authStore.role === 'yonetici' ? 'Y' : 'S'" shape="circle" size="normal" />
          <span class="role-badge">{{ authStore.role === 'yonetici' ? 'Yönetici' : 'Sakin' }}</span>
        </div>
        <Button label="Şifre değiştir" icon="pi pi-key" text size="small" @click="openSifreDialog" />
        <Button label="Çıkış yap" icon="pi pi-sign-out" text severity="secondary" size="small" @click="handleLogout" />
      </div>
    </aside>

    <main class="content">
      <router-view />
    </main>
  </div>

  <Dialog v-model:visible="isSifreDialogVisible" modal header="Şifremi Değiştir" style="width: 380px">
    <div class="form-field">
      <label for="eskiSifre">Eski Şifre</label>
      <Password inputId="eskiSifre" v-model="sifreForm.eskiSifre" :feedback="false" toggleMask fluid />
    </div>
    <div class="form-field">
      <label for="yeniSifre">Yeni Şifre</label>
      <Password inputId="yeniSifre" v-model="sifreForm.yeniSifre" :feedback="false" toggleMask fluid />
    </div>
    <template #footer>
      <Button label="Vazgeç" severity="secondary" @click="isSifreDialogVisible = false" />
      <Button label="Değiştir" @click="sifreDegistir" />
    </template>
  </Dialog>
</template>

<style scoped>
.app-shell {
  display: flex;
  min-height: 100vh;
}
.app-shell.no-nav {
  display: block;
}

.sidebar {
  width: 230px;
  flex-shrink: 0;
  background: #ffffff;
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  padding: 1.25rem 1rem;
  position: sticky;
  top: 0;
  height: 100vh;
}

.brand {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.5rem 0.5rem 1.5rem;
  margin-bottom: 0.5rem;
  border-bottom: 1px solid var(--border);
}
.brand-icon {
  font-size: 1.4rem;
  color: var(--p-primary-color);
}
.brand-text {
  font-weight: 700;
  font-size: 0.95rem;
  line-height: 1.2;
}

.nav-links {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  flex: 1;
}
.nav-link {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.6rem 0.75rem;
  border-radius: 8px;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 0.9rem;
  font-weight: 500;
  transition: background 0.15s, color 0.15s;
}
.nav-link:hover {
  background: var(--surface);
  color: var(--text);
}
.nav-link.router-link-exact-active {
  background: color-mix(in srgb, var(--p-primary-color) 12%, white);
  color: var(--p-primary-color);
}
.nav-link span:first-child {
  font-size: 1rem;
  width: 1.1rem;
  text-align: center;
}

.sidebar-footer {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  padding-top: 0.75rem;
  border-top: 1px solid var(--border);
}
.user-chip {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.35rem 0.5rem 0.75rem;
}
.role-badge {
  font-size: 0.85rem;
  font-weight: 600;
}

.content {
  flex: 1;
  padding: 2rem 2.5rem;
  max-width: 1100px;
}

.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
}
</style>
