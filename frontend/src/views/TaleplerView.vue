<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import apiClient from '../api/client'
import { useToast } from 'primevue/usetoast'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import Textarea from 'primevue/textarea'
import Checkbox from 'primevue/checkbox'
import Tag from 'primevue/tag'

const router = useRouter()
const toast = useToast()

const talepler = ref([])
const isLoading = ref(true)
const isDialogVisible = ref(false)
const form = ref({ baslik: '', aciklama: '', isimGizli: false })

async function loadTalepler() {
  isLoading.value = true
  try {
    const response = await apiClient.get('/talepler')
    talepler.value = response.data
  } finally {
    isLoading.value = false
  }
}

onMounted(loadTalepler)

function openCreateDialog() {
  form.value = { baslik: '', aciklama: '', isimGizli: false }
  isDialogVisible.value = true
}

async function saveTalep() {
  try {
    await apiClient.post('/talepler', form.value)
    toast.add({ severity: 'success', summary: 'Talep oluşturuldu', life: 3000 })
    isDialogVisible.value = false
    await loadTalepler()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'İşlem başarısız', life: 4000 })
  }
}

function durumSeverity(durum) {
  if (durum === 'acik') return 'danger'
  if (durum === 'islemde') return 'warn'
  return 'success'
}

function goToDetail(talep) {
  router.push({ name: 'talep-detay', params: { id: talep.id } })
}
</script>

<template>
  <div>
    <div class="header">
      <h1>Talepler</h1>
      <Button label="Yeni Talep" icon="pi pi-plus" @click="openCreateDialog" />
    </div>

    <DataTable :value="talepler" :loading="isLoading" dataKey="id">
      <Column field="baslik" header="Başlık" />
      <Column header="Gönderen">
        <template #body="{ data }">
          {{ data.olusturanKullanici ? data.olusturanKullanici.adSoyad : 'Anonim' }}
        </template>
      </Column>
      <Column header="Durum">
        <template #body="{ data }">
          <Tag :severity="durumSeverity(data.durum)" :value="data.durum" />
        </template>
      </Column>
      <Column header="">
        <template #body="{ data }">
          <Button label="Detay" text size="small" @click="goToDetail(data)" />
        </template>
      </Column>
    </DataTable>

    <Dialog v-model:visible="isDialogVisible" modal header="Yeni Talep" style="width: 450px">
      <div class="form-field">
        <label for="baslik">Başlık</label>
        <InputText id="baslik" v-model="form.baslik" />
      </div>
      <div class="form-field">
        <label for="aciklama">Açıklama</label>
        <Textarea id="aciklama" v-model="form.aciklama" rows="4" />
      </div>
      <div class="form-field checkbox-field">
        <Checkbox v-model="form.isimGizli" inputId="isimGizli" binary />
        <label for="isimGizli">İsmimi gizle (sadece admin görsün)</label>
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" @click="isDialogVisible = false" />
        <Button label="Gönder" @click="saveTalep" />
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
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
}
.checkbox-field {
  flex-direction: row;
  align-items: center;
  gap: 0.5rem;
}
</style>
