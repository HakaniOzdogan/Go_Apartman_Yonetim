<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import Textarea from 'primevue/textarea'
import Card from 'primevue/card'
import Skeleton from 'primevue/skeleton'

const authStore = useAuthStore()
const toast = useToast()
const confirm = useConfirm()

const duyurular = ref([])
const isLoading = ref(true)
const isDialogVisible = ref(false)
const form = ref({ baslik: '', icerik: '' })

async function loadDuyurular() {
  isLoading.value = true
  try {
    const response = await apiClient.get('/duyurular')
    duyurular.value = response.data
  } finally {
    isLoading.value = false
  }
}

onMounted(loadDuyurular)

function openCreateDialog() {
  form.value = { baslik: '', icerik: '' }
  isDialogVisible.value = true
}

async function saveDuyuru() {
  try {
    await apiClient.post('/duyurular', form.value)
    toast.add({ severity: 'success', summary: 'Duyuru yayınlandı', life: 3000 })
    isDialogVisible.value = false
    await loadDuyurular()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'İşlem başarısız', life: 4000 })
  }
}

function confirmDelete(duyuru) {
  confirm.require({
    message: `"${duyuru.baslik}" duyurusunu silmek istediğine emin misin?`,
    header: 'Silme onayı',
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: 'Sil',
    rejectLabel: 'Vazgeç',
    accept: async () => {
      try {
        await apiClient.delete(`/duyurular/${duyuru.id}`)
        toast.add({ severity: 'success', summary: 'Duyuru silindi', life: 3000 })
        await loadDuyurular()
      } catch (err) {
        toast.add({ severity: 'error', summary: err.response?.data?.error || 'Silinemedi', life: 4000 })
      }
    },
  })
}
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h1>Duyurular</h1>
        <p class="subtitle">Apartman geneli önemli bilgilendirmeler.</p>
      </div>
      <Button
        v-if="authStore.role === 'yonetici'"
        label="Yeni Duyuru"
        icon="pi pi-plus"
        @click="openCreateDialog"
      />
    </div>

    <div v-if="isLoading" class="duyuru-grid">
      <Skeleton v-for="i in 2" :key="i" height="6rem" borderRadius="12px" />
    </div>

    <Card v-else-if="duyurular.length === 0" class="empty-card">
      <template #content>
        <div class="empty-state">
          <span class="pi pi-megaphone empty-icon"></span>
          <p>Henüz duyuru yayınlanmamış.</p>
        </div>
      </template>
    </Card>

    <div v-else class="duyuru-grid">
      <Card v-for="duyuru in duyurular" :key="duyuru.id" class="duyuru-card">
        <template #title>
          <div class="duyuru-title-row">
            <span>{{ duyuru.baslik }}</span>
            <Button
              v-if="authStore.role === 'yonetici'"
              icon="pi pi-trash"
              text
              rounded
              severity="danger"
              size="small"
              @click="confirmDelete(duyuru)"
            />
          </div>
        </template>
        <template #content>
          <p class="duyuru-icerik">{{ duyuru.icerik }}</p>
        </template>
      </Card>
    </div>

    <Dialog v-model:visible="isDialogVisible" modal header="Yeni Duyuru" style="width: 450px">
      <div class="form-field">
        <label for="baslik">Başlık</label>
        <InputText id="baslik" v-model="form.baslik" fluid />
      </div>
      <div class="form-field">
        <label for="icerik">İçerik</label>
        <Textarea id="icerik" v-model="form.icerik" rows="4" fluid />
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" text @click="isDialogVisible = false" />
        <Button label="Yayınla" @click="saveDuyuru" />
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1.5rem;
}
.subtitle {
  color: var(--text-muted);
  margin: 0;
}
.duyuru-grid {
  display: grid;
  gap: 1rem;
}
.duyuru-title-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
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
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
}
</style>
