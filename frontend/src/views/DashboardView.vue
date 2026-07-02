<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'
import Card from 'primevue/card'
import Skeleton from 'primevue/skeleton'

const authStore = useAuthStore()
const duyurular = ref([])
const isLoading = ref(true)

onMounted(async () => {
  try {
    const response = await apiClient.get('/duyurular')
    duyurular.value = response.data.slice(0, 5)
  } finally {
    isLoading.value = false
  }
})
</script>

<template>
  <div>
    <div class="page-header">
      <h1>
        Hoş geldin{{ authStore.role === 'yonetici' ? ', yönetici' : '' }}
        <span class="wave">👋</span>
      </h1>
      <p class="subtitle">Apartmanla ilgili son gelişmeler burada.</p>
    </div>

    <h2>Son Duyurular</h2>

    <div v-if="isLoading" class="duyuru-grid">
      <Skeleton v-for="i in 2" :key="i" height="6rem" borderRadius="12px" />
    </div>

    <Card v-else-if="duyurular.length === 0" class="empty-card">
      <template #content>
        <div class="empty-state">
          <span class="pi pi-megaphone empty-icon"></span>
          <p>Henüz bir duyuru yok.</p>
        </div>
      </template>
    </Card>

    <div v-else class="duyuru-grid">
      <Card v-for="duyuru in duyurular" :key="duyuru.id" class="duyuru-card">
        <template #title>{{ duyuru.baslik }}</template>
        <template #content>
          <p class="duyuru-icerik">{{ duyuru.icerik }}</p>
        </template>
      </Card>
    </div>
  </div>
</template>

<style scoped>
.page-header {
  margin-bottom: 2rem;
}
.subtitle {
  color: var(--text-muted);
  margin: 0;
}
.wave {
  display: inline-block;
}
.duyuru-grid {
  display: grid;
  gap: 1rem;
}
.duyuru-icerik {
  color: var(--text-muted);
  margin: 0;
  line-height: 1.5;
}
.empty-card,
.duyuru-card {
  border: 1px solid var(--border);
  box-shadow: none;
}
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
  padding: 1.5rem 0;
  color: var(--text-muted);
}
.empty-icon {
  font-size: 1.8rem;
}
</style>
