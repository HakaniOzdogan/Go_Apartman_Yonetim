<script setup>
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'
import { useToast } from 'primevue/usetoast'
import Button from 'primevue/button'
import Textarea from 'primevue/textarea'
import Tag from 'primevue/tag'
import Select from 'primevue/select'
import Card from 'primevue/card'
import Avatar from 'primevue/avatar'
import Skeleton from 'primevue/skeleton'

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

function durumLabel(durum) {
  if (durum === 'acik') return 'Açık'
  if (durum === 'islemde') return 'İşlemde'
  return 'Kapalı'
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
  <div class="page">
    <RouterLink to="/talepler" class="back-link">
      <span class="pi pi-arrow-left"></span>
      Taleplere dön
    </RouterLink>

    <div v-if="isLoading" class="skeleton-block">
      <Skeleton height="2rem" width="60%" />
      <Skeleton height="1rem" width="30%" />
      <Skeleton height="6rem" />
    </div>

    <Card v-else-if="!talep" class="empty-card">
      <template #content>Talep bulunamadı.</template>
    </Card>

    <template v-else>
      <Card class="talep-card">
        <template #content>
          <div class="talep-header">
            <h1>{{ talep.baslik }}</h1>
            <Select
              v-if="authStore.role === 'yonetici'"
              :modelValue="talep.durum"
              :options="durumSecenekleri"
              optionLabel="label"
              optionValue="value"
              @update:modelValue="durumDegistir"
            />
            <Tag v-else :severity="durumSeverity(talep.durum)" :value="durumLabel(talep.durum)" />
          </div>
          <p class="meta">
            <span class="pi pi-user"></span>
            {{ talep.olusturanKullanici ? talep.olusturanKullanici.adSoyad : 'Anonim' }}
          </p>
          <p class="aciklama">{{ talep.aciklama }}</p>
        </template>
      </Card>

      <h2>Yorumlar ({{ talep.yorumlar?.length || 0 }})</h2>

      <div v-if="!talep.yorumlar || talep.yorumlar.length === 0" class="no-comment">
        Henüz yorum yok, ilk yorumu sen yaz.
      </div>
      <ul v-else class="yorum-list">
        <li v-for="yorum in talep.yorumlar" :key="yorum.id" class="yorum-item">
          <Avatar :label="(yorum.kullanici?.adSoyad || '?').charAt(0)" shape="circle" size="normal" />
          <div class="yorum-body">
            <strong>{{ yorum.kullanici?.adSoyad || '—' }}</strong>
            <p>{{ yorum.yorum }}</p>
          </div>
        </li>
      </ul>

      <div class="yorum-form">
        <Textarea v-model="yeniYorum" rows="2" placeholder="Yorum yaz..." fluid autoResize />
        <Button label="Gönder" icon="pi pi-send" @click="gonderYorum" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.page {
  max-width: 720px;
}
.back-link {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 0.9rem;
  margin-bottom: 1.25rem;
}
.back-link:hover {
  color: var(--p-primary-color);
}
.skeleton-block {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.talep-card,
.empty-card {
  border: 1px solid var(--border);
  box-shadow: none;
  margin-bottom: 1.5rem;
}
.talep-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
}
.talep-header h1 {
  margin: 0;
}
.meta {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  color: var(--text-muted);
  font-size: 0.9rem;
  margin: 0.5rem 0 1rem;
}
.aciklama {
  margin: 0;
  line-height: 1.6;
}
.no-comment {
  color: var(--text-muted);
  font-style: italic;
  margin-bottom: 1rem;
}
.yorum-list {
  list-style: none;
  padding: 0;
  margin: 0 0 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}
.yorum-item {
  display: flex;
  gap: 0.75rem;
  align-items: flex-start;
}
.yorum-body {
  background: #ffffff;
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0.6rem 0.9rem;
  flex: 1;
}
.yorum-body p {
  margin: 0.25rem 0 0;
  color: var(--text);
}
.yorum-form {
  display: flex;
  gap: 0.5rem;
  align-items: flex-end;
}
</style>
