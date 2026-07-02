<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import InputText from 'primevue/inputtext'
import Password from 'primevue/password'
import Button from 'primevue/button'
import Message from 'primevue/message'

const username = ref('')
const password = ref('')
const errorMessage = ref('')
const isSubmitting = ref(false)

const authStore = useAuthStore()
const router = useRouter()

async function handleSubmit() {
  errorMessage.value = ''
  isSubmitting.value = true

  try {
    await authStore.login(username.value, password.value)
    router.push({ name: 'dashboard' })
  } catch (err) {
    errorMessage.value = err.response?.data?.error || 'Giriş yapılamadı'
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-panel">
      <div class="brand-mark">
        <span class="pi pi-building-columns"></span>
      </div>
      <h1>Apartman Yönetim</h1>
      <p class="subtitle">Devam etmek için giriş yap</p>

      <form class="login-form" @submit.prevent="handleSubmit">
        <div class="form-field">
          <label for="username">Kullanıcı adı</label>
          <InputText id="username" v-model="username" required fluid autofocus />
        </div>

        <div class="form-field">
          <label for="password">Şifre</label>
          <Password inputId="password" v-model="password" :feedback="false" toggleMask required fluid />
        </div>

        <Message v-if="errorMessage" severity="error" :closable="false">{{ errorMessage }}</Message>

        <Button
          type="submit"
          :label="isSubmitting ? 'Giriş yapılıyor...' : 'Giriş yap'"
          icon="pi pi-sign-in"
          :loading="isSubmitting"
          fluid
        />
      </form>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: radial-gradient(circle at top left, color-mix(in srgb, var(--p-primary-color) 18%, white), var(--surface) 60%);
}
.login-panel {
  width: 100%;
  max-width: 360px;
  padding: 2.5rem 2rem;
  background: #ffffff;
  border-radius: 16px;
  border: 1px solid var(--border);
  box-shadow: 0 20px 40px -20px rgba(31, 35, 51, 0.25);
  text-align: center;
}
.brand-mark {
  width: 3rem;
  height: 3rem;
  margin: 0 auto 1rem;
  border-radius: 12px;
  background: color-mix(in srgb, var(--p-primary-color) 15%, white);
  color: var(--p-primary-color);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.4rem;
}
.login-panel h1 {
  margin-bottom: 0.25rem;
}
.subtitle {
  color: var(--text-muted);
  margin: 0 0 1.75rem;
}
.login-form {
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
  text-align: left;
}
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.form-field label {
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--text-muted);
}
</style>
