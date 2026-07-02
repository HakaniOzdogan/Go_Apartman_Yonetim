<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'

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
    <h1>Hoş geldin{{ authStore.role === 'yonetici' ? ', yönetici' : '' }}</h1>

    <h2>Son duyurular</h2>
    <p v-if="isLoading">Yükleniyor...</p>
    <p v-else-if="duyurular.length === 0">Henüz duyuru yok.</p>
    <ul v-else class="duyuru-list">
      <li v-for="duyuru in duyurular" :key="duyuru.id">
        <strong>{{ duyuru.baslik }}</strong>
        <p>{{ duyuru.icerik }}</p>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.duyuru-list {
  list-style: none;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.duyuru-list li {
  border: 1px solid #e5e4e7;
  border-radius: 8px;
  padding: 1rem;
}
</style>
