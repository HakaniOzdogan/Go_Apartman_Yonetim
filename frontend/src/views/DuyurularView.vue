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
    <div class="header">
      <h1>Duyurular</h1>
      <Button
        v-if="authStore.role === 'yonetici'"
        label="Yeni Duyuru"
        icon="pi pi-plus"
        @click="openCreateDialog"
      />
    </div>

    <p v-if="isLoading">Yükleniyor...</p>
    <p v-else-if="duyurular.length === 0">Henüz duyuru yok.</p>
    <ul v-else class="duyuru-list">
      <li v-for="duyuru in duyurular" :key="duyuru.id">
        <div class="duyuru-header">
          <strong>{{ duyuru.baslik }}</strong>
          <Button
            v-if="authStore.role === 'yonetici'"
            icon="pi pi-trash"
            text
            severity="danger"
            size="small"
            @click="confirmDelete(duyuru)"
          />
        </div>
        <p>{{ duyuru.icerik }}</p>
      </li>
    </ul>

    <Dialog v-model:visible="isDialogVisible" modal header="Yeni Duyuru" style="width: 450px">
      <div class="form-field">
        <label for="baslik">Başlık</label>
        <InputText id="baslik" v-model="form.baslik" />
      </div>
      <div class="form-field">
        <label for="icerik">İçerik</label>
        <Textarea id="icerik" v-model="form.icerik" rows="4" />
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" @click="isDialogVisible = false" />
        <Button label="Yayınla" @click="saveDuyuru" />
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}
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
.duyuru-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
}
</style>
