<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputNumber from 'primevue/inputnumber'
import Tag from 'primevue/tag'
import Card from 'primevue/card'

const AY_ADLARI = ['Ocak', 'Şubat', 'Mart', 'Nisan', 'Mayıs', 'Haziran', 'Temmuz', 'Ağustos', 'Eylül', 'Ekim', 'Kasım', 'Aralık']

const authStore = useAuthStore()
const toast = useToast()
const confirm = useConfirm()

const aidatlar = ref([])
const isLoading = ref(true)

const isDialogVisible = ref(false)
const isBulk = ref(false)
const form = ref({ daireId: null, donemAy: null, donemYil: null, tutar: null })

async function loadAidatlar() {
  isLoading.value = true
  try {
    const response = await apiClient.get('/aidatlar')
    aidatlar.value = response.data
  } finally {
    isLoading.value = false
  }
}

onMounted(loadAidatlar)

function openCreateDialog(bulk) {
  isBulk.value = bulk
  form.value = { daireId: null, donemAy: null, donemYil: null, tutar: null }
  isDialogVisible.value = true
}

async function saveAidat() {
  const payload = {
    donemAy: form.value.donemAy,
    donemYil: form.value.donemYil,
    tutar: String(form.value.tutar),
  }

  try {
    if (isBulk.value) {
      await apiClient.post('/aidatlar/topluca', payload)
      toast.add({ severity: 'success', summary: 'Tüm dairelere aidat oluşturuldu', life: 3000 })
    } else {
      await apiClient.post('/aidatlar', { ...payload, daireId: form.value.daireId })
      toast.add({ severity: 'success', summary: 'Aidat oluşturuldu', life: 3000 })
    }
    isDialogVisible.value = false
    await loadAidatlar()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'İşlem başarısız', life: 4000 })
  }
}

async function toggleOdendi(aidat) {
  try {
    await apiClient.patch(`/aidatlar/${aidat.id}`, { odendiMi: !aidat.odendiMi })
    toast.add({ severity: 'success', summary: 'Ödeme durumu güncellendi', life: 3000 })
    await loadAidatlar()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'Güncellenemedi', life: 4000 })
  }
}

function confirmDelete(aidat) {
  confirm.require({
    message: `${aidat.donemAy}/${aidat.donemYil} dönemi aidat kaydını silmek istediğine emin misin?`,
    header: 'Silme onayı',
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: 'Sil',
    rejectLabel: 'Vazgeç',
    accept: async () => {
      try {
        await apiClient.delete(`/aidatlar/${aidat.id}`)
        toast.add({ severity: 'success', summary: 'Aidat kaydı silindi', life: 3000 })
        await loadAidatlar()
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
        <h1>Aidatlar</h1>
        <p class="subtitle">
          {{ authStore.role === 'yonetici' ? 'Tüm dairelerin aidat kayıtları.' : 'Kendi dairene ait aidat kayıtların.' }}
        </p>
      </div>
      <div v-if="authStore.role === 'yonetici'" class="header-actions">
        <Button label="Yeni Aidat" icon="pi pi-plus" @click="openCreateDialog(false)" />
        <Button
          label="Tüm Dairelere Toplu"
          icon="pi pi-copy"
          severity="secondary"
          outlined
          @click="openCreateDialog(true)"
        />
      </div>
    </div>

    <Card class="table-card">
      <template #content>
        <DataTable :value="aidatlar" :loading="isLoading" dataKey="id" stripedRows paginator :rows="10">
          <template #empty>
            <div class="empty-state">
              <span class="pi pi-wallet empty-icon"></span>
              <p>Henüz aidat kaydı yok.</p>
            </div>
          </template>
          <Column header="Daire">
            <template #body="{ data }">{{ data.daire?.daireNo || `#${data.daireId}` }}</template>
          </Column>
          <Column header="Dönem">
            <template #body="{ data }">{{ AY_ADLARI[data.donemAy - 1] }} {{ data.donemYil }}</template>
          </Column>
          <Column field="tutar" header="Tutar">
            <template #body="{ data }">{{ data.tutar }} ₺</template>
          </Column>
          <Column header="Durum">
            <template #body="{ data }">
              <Tag :severity="data.odendiMi ? 'success' : 'danger'" :value="data.odendiMi ? 'Ödendi' : 'Ödenmedi'" />
            </template>
          </Column>
          <Column v-if="authStore.role === 'yonetici'" header="" style="width: 220px">
            <template #body="{ data }">
              <Button
                :label="data.odendiMi ? 'Ödenmedi işaretle' : 'Ödendi işaretle'"
                text
                size="small"
                @click="toggleOdendi(data)"
              />
              <Button icon="pi pi-trash" text rounded severity="danger" size="small" @click="confirmDelete(data)" />
            </template>
          </Column>
        </DataTable>
      </template>
    </Card>

    <Dialog
      v-model:visible="isDialogVisible"
      modal
      :header="isBulk ? 'Tüm Dairelere Aidat Oluştur' : 'Yeni Aidat'"
      style="width: 400px"
    >
      <div v-if="!isBulk" class="form-field">
        <label for="daireId">Daire ID</label>
        <InputNumber inputId="daireId" v-model="form.daireId" :useGrouping="false" fluid />
      </div>
      <div class="form-field">
        <label for="donemAy">Dönem Ay (1-12)</label>
        <InputNumber inputId="donemAy" v-model="form.donemAy" :useGrouping="false" :min="1" :max="12" fluid />
      </div>
      <div class="form-field">
        <label for="donemYil">Dönem Yıl</label>
        <InputNumber inputId="donemYil" v-model="form.donemYil" :useGrouping="false" fluid />
      </div>
      <div class="form-field">
        <label for="tutar">Tutar (₺)</label>
        <InputNumber inputId="tutar" v-model="form.tutar" mode="decimal" :minFractionDigits="2" fluid />
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" text @click="isDialogVisible = false" />
        <Button label="Kaydet" @click="saveAidat" />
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
.header-actions {
  display: flex;
  gap: 0.5rem;
}
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
}
</style>
