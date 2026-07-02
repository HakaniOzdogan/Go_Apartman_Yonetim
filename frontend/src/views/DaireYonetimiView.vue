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
    <div class="header">
      <h1>Daireler</h1>
      <Button label="Yeni Daire" icon="pi pi-plus" @click="openCreateDialog" />
    </div>

    <DataTable :value="daireler" :loading="isLoading" dataKey="id">
      <Column field="daireNo" header="Daire No" />
      <Column field="kat" header="Kat" />
      <Column field="metrekare" header="Metrekare" />
      <Column header="İşlemler">
        <template #body="{ data }">
          <Button icon="pi pi-pencil" text @click="openEditDialog(data)" />
          <Button icon="pi pi-trash" text severity="danger" @click="confirmDelete(data)" />
        </template>
      </Column>
    </DataTable>

    <Dialog
      v-model:visible="isDialogVisible"
      modal
      :header="isEditing ? 'Daireyi Düzenle' : 'Yeni Daire'"
      style="width: 400px"
    >
      <div class="form-field">
        <label for="daireNo">Daire No</label>
        <InputText id="daireNo" v-model="form.daireNo" />
      </div>
      <div class="form-field">
        <label for="kat">Kat</label>
        <InputNumber inputId="kat" v-model="form.kat" :useGrouping="false" />
      </div>
      <div class="form-field">
        <label for="metrekare">Metrekare</label>
        <InputNumber inputId="metrekare" v-model="form.metrekare" :useGrouping="false" />
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" @click="isDialogVisible = false" />
        <Button label="Kaydet" @click="saveDaire" />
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
</style>
