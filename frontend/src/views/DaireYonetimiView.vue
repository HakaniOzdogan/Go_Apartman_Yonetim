<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import InputNumber from 'primevue/inputnumber'
import Card from 'primevue/card'

const toast = useToast()
const confirm = useConfirm()

const daireler = ref([])
const isLoading = ref(true)

const isDialogVisible = ref(false)
const isEditing = ref(false)
const form = ref({ id: null, daireNo: '', kat: null, metrekare: null })

async function loadDaireler() {
  isLoading.value = true
  try {
    const response = await apiClient.get('/daireler')
    daireler.value = response.data
  } finally {
    isLoading.value = false
  }
}

onMounted(loadDaireler)

function openCreateDialog() {
  isEditing.value = false
  form.value = { id: null, daireNo: '', kat: null, metrekare: null }
  isDialogVisible.value = true
}

function openEditDialog(daire) {
  isEditing.value = true
  form.value = { id: daire.id, daireNo: daire.daireNo, kat: daire.kat, metrekare: daire.metrekare }
  isDialogVisible.value = true
}

async function saveDaire() {
  const payload = {
    daireNo: form.value.daireNo,
    kat: form.value.kat,
    metrekare: form.value.metrekare,
  }

  try {
    if (isEditing.value) {
      await apiClient.patch(`/daireler/${form.value.id}`, payload)
      toast.add({ severity: 'success', summary: 'Daire güncellendi', life: 3000 })
    } else {
      await apiClient.post('/daireler', payload)
      toast.add({ severity: 'success', summary: 'Daire oluşturuldu', life: 3000 })
    }
    isDialogVisible.value = false
    await loadDaireler()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'İşlem başarısız', life: 4000 })
  }
}

function confirmDelete(daire) {
  confirm.require({
    message: `"${daire.daireNo}" dairesini silmek istediğine emin misin? Bağlı aidat/talep kayıtları da silinecek.`,
    header: 'Silme onayı',
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: 'Sil',
    rejectLabel: 'Vazgeç',
    accept: async () => {
      try {
        await apiClient.delete(`/daireler/${daire.id}`)
        toast.add({ severity: 'success', summary: 'Daire silindi', life: 3000 })
        await loadDaireler()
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
        <h1>Daireler</h1>
        <p class="subtitle">Apartmandaki tüm dairelerin listesi.</p>
      </div>
      <Button label="Yeni Daire" icon="pi pi-plus" @click="openCreateDialog" />
    </div>

    <Card class="table-card">
      <template #content>
        <DataTable :value="daireler" :loading="isLoading" dataKey="id" stripedRows paginator :rows="10">
          <template #empty>
            <div class="empty-state">
              <span class="pi pi-building empty-icon"></span>
              <p>Henüz daire eklenmemiş.</p>
            </div>
          </template>
          <Column field="daireNo" header="Daire No" />
          <Column field="kat" header="Kat" />
          <Column field="metrekare" header="Metrekare">
            <template #body="{ data }">{{ data.metrekare ?? '—' }} m²</template>
          </Column>
          <Column header="" style="width: 100px">
            <template #body="{ data }">
              <Button icon="pi pi-pencil" text rounded @click="openEditDialog(data)" />
              <Button icon="pi pi-trash" text rounded severity="danger" @click="confirmDelete(data)" />
            </template>
          </Column>
        </DataTable>
      </template>
    </Card>

    <Dialog
      v-model:visible="isDialogVisible"
      modal
      :header="isEditing ? 'Daireyi Düzenle' : 'Yeni Daire'"
      style="width: 400px"
    >
      <div class="form-field">
        <label for="daireNo">Daire No</label>
        <InputText id="daireNo" v-model="form.daireNo" fluid />
      </div>
      <div class="form-field">
        <label for="kat">Kat</label>
        <InputNumber inputId="kat" v-model="form.kat" :useGrouping="false" fluid />
      </div>
      <div class="form-field">
        <label for="metrekare">Metrekare</label>
        <InputNumber inputId="metrekare" v-model="form.metrekare" :useGrouping="false" fluid />
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" text @click="isDialogVisible = false" />
        <Button label="Kaydet" @click="saveDaire" />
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
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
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
