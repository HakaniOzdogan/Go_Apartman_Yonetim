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
import Card from 'primevue/card'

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

function durumLabel(durum) {
  if (durum === 'acik') return 'Açık'
  if (durum === 'islemde') return 'İşlemde'
  return 'Kapalı'
}

function goToDetail(talep) {
  router.push({ name: 'talep-detay', params: { id: talep.id } })
}
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h1>Talepler</h1>
        <p class="subtitle">Tüm sakinlerin paylaştığı talep ve şikayetler.</p>
      </div>
      <Button label="Yeni Talep" icon="pi pi-plus" @click="openCreateDialog" />
    </div>

    <Card class="table-card">
      <template #content>
        <DataTable
          :value="talepler"
          :loading="isLoading"
          dataKey="id"
          stripedRows
          paginator
          :rows="10"
          class="clickable-rows"
          @row-click="(e) => goToDetail(e.data)"
        >
          <template #empty>
            <div class="empty-state">
              <span class="pi pi-comments empty-icon"></span>
              <p>Henüz talep oluşturulmamış.</p>
            </div>
          </template>
          <Column field="baslik" header="Başlık" />
          <Column header="Gönderen">
            <template #body="{ data }">
              <span :class="{ 'anon-label': !data.olusturanKullanici }">
                {{ data.olusturanKullanici ? data.olusturanKullanici.adSoyad : 'Anonim' }}
              </span>
            </template>
          </Column>
          <Column header="Durum">
            <template #body="{ data }">
              <Tag :severity="durumSeverity(data.durum)" :value="durumLabel(data.durum)" />
            </template>
          </Column>
          <Column header="" style="width: 3rem">
            <template #body>
              <span class="pi pi-chevron-right row-arrow"></span>
            </template>
          </Column>
        </DataTable>
      </template>
    </Card>

    <Dialog v-model:visible="isDialogVisible" modal header="Yeni Talep" style="width: 450px">
      <div class="form-field">
        <label for="baslik">Başlık</label>
        <InputText id="baslik" v-model="form.baslik" fluid />
      </div>
      <div class="form-field">
        <label for="aciklama">Açıklama</label>
        <Textarea id="aciklama" v-model="form.aciklama" rows="4" fluid />
      </div>
      <div class="form-field checkbox-field">
        <Checkbox v-model="form.isimGizli" inputId="isimGizli" binary />
        <label for="isimGizli">İsmimi gizle (sadece admin görsün)</label>
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" text @click="isDialogVisible = false" />
        <Button label="Gönder" @click="saveTalep" />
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
.table-card {
  border: 1px solid var(--border);
  box-shadow: none;
}
.clickable-rows :deep(.p-datatable-tbody > tr) {
  cursor: pointer;
}
.anon-label {
  color: var(--text-muted);
  font-style: italic;
}
.row-arrow {
  color: var(--text-muted);
  font-size: 0.8rem;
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
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
  padding: 2rem 0;
  color: var(--text-muted);
}
.empty-icon {
  font-size: 1.8rem;
}
</style>
