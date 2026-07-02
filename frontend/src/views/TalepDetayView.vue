<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'
import { useToast } from 'primevue/usetoast'
import Button from 'primevue/button'
import Textarea from 'primevue/textarea'
import Tag from 'primevue/tag'
import Select from 'primevue/select'

const props = defineProps({ id: { type: [String, Number], required: true } })

const authStore = useAuthStore()
const toast = useToast()

const talep = ref(null)
const isLoading = ref(true)
const yeniYorum = ref('')

function durumSeverity(durum) {
  if (durum === 'acik') return 'danger'
  if (durum === 'islemde') return 'warn'
  return 'success'
}

const durumSecenekleri = [
  { label: 'Açık', value: 'acik' },
  { label: 'İşlemde', value: 'islemde' },
  { label: 'Kapalı', value: 'kapali' },
]

async function loadTalep() {
  isLoading.value = true
  try {
    const response = await apiClient.get(`/talepler/${props.id}`)
    talep.value = response.data
  } finally {
    isLoading.value = false
  }
}

onMounted(loadTalep)

async function gonderYorum() {
  if (!yeniYorum.value.trim()) return
  try {
    await apiClient.post(`/talepler/${props.id}/yorumlar`, { yorum: yeniYorum.value })
    yeniYorum.value = ''
    await loadTalep()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'Yorum eklenemedi', life: 4000 })
  }
}

async function durumDegistir(yeniDurum) {
  try {
    await apiClient.patch(`/talepler/${props.id}`, { durum: yeniDurum })
    toast.add({ severity: 'success', summary: 'Durum güncellendi', life: 3000 })
    await loadTalep()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'Güncellenemedi', life: 4000 })
  }
}
</script>

<template>
  <div v-if="isLoading">Yükleniyor...</div>
  <div v-else-if="!talep">Talep bulunamadı.</div>
  <div v-else class="talep-detay">
    <h1>{{ talep.baslik }}</h1>
    <p class="meta">
      Gönderen: {{ talep.olusturanKullanici ? talep.olusturanKullanici.adSoyad : 'Anonim' }}
    </p>
    <p>{{ talep.aciklama }}</p>

    <div v-if="authStore.role === 'yonetici'" class="durum-degistir">
      <label>Durum:</label>
      <Select
        :modelValue="talep.durum"
        :options="durumSecenekleri"
        optionLabel="label"
        optionValue="value"
        @update:modelValue="durumDegistir"
      />
    </div>
    <Tag v-else :severity="durumSeverity(talep.durum)" :value="talep.durum" />

    <h2>Yorumlar</h2>
    <ul class="yorum-list">
      <li v-for="yorum in talep.yorumlar" :key="yorum.id">
        <strong>{{ yorum.kullanici?.adSoyad || '—' }}</strong>
        <p>{{ yorum.yorum }}</p>
      </li>
    </ul>
    <p v-if="!talep.yorumlar || talep.yorumlar.length === 0">Henüz yorum yok.</p>

    <div class="yorum-form">
      <Textarea v-model="yeniYorum" rows="2" placeholder="Yorum yaz..." />
      <Button label="Gönder" @click="gonderYorum" />
    </div>
  </div>
</template>

<style scoped>
.meta {
  color: #6b6375;
  font-size: 0.9rem;
}
.durum-degistir {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin: 1rem 0;
}
.yorum-list {
  list-style: none;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.yorum-list li {
  border: 1px solid #e5e4e7;
  border-radius: 8px;
  padding: 0.75rem;
}
.yorum-form {
  display: flex;
  gap: 0.5rem;
  margin-top: 1rem;
  align-items: flex-start;
}
.yorum-form :deep(textarea) {
  flex: 1;
}
</style>
