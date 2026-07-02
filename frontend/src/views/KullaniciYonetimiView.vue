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
import Password from 'primevue/password'
import Select from 'primevue/select'
import InputNumber from 'primevue/inputnumber'
import Card from 'primevue/card'
import Tag from 'primevue/tag'
import Avatar from 'primevue/avatar'

const toast = useToast()
const confirm = useConfirm()

const kullanicilar = ref([])
const isLoading = ref(true)

const isDialogVisible = ref(false)
const isEditing = ref(false)
const form = ref({ id: null, adSoyad: '', username: '', password: '', role: 'sakin', daireId: null })

const isSifreDialogVisible = ref(false)
const sifreForm = ref({ id: null, yeniSifre: '' })

const rolSecenekleri = [
  { label: 'Yönetici', value: 'yonetici' },
  { label: 'Sakin', value: 'sakin' },
]

async function loadKullanicilar() {
  isLoading.value = true
  try {
    const response = await apiClient.get('/kullanicilar')
    kullanicilar.value = response.data
  } finally {
    isLoading.value = false
  }
}

onMounted(loadKullanicilar)

function openCreateDialog() {
  isEditing.value = false
  form.value = { id: null, adSoyad: '', username: '', password: '', role: 'sakin', daireId: null }
  isDialogVisible.value = true
}

function openEditDialog(kullanici) {
  isEditing.value = true
  form.value = {
    id: kullanici.id,
    adSoyad: kullanici.adSoyad,
    username: kullanici.username,
    password: '',
    role: kullanici.role,
    daireId: kullanici.daireId,
  }
  isDialogVisible.value = true
}

async function saveKullanici() {
  try {
    if (isEditing.value) {
      await apiClient.patch(`/kullanicilar/${form.value.id}`, {
        adSoyad: form.value.adSoyad,
        role: form.value.role,
        daireId: form.value.daireId,
      })
      toast.add({ severity: 'success', summary: 'Kullanıcı güncellendi', life: 3000 })
    } else {
      await apiClient.post('/kullanicilar', {
        adSoyad: form.value.adSoyad,
        username: form.value.username,
        password: form.value.password,
        role: form.value.role,
        daireId: form.value.daireId,
      })
      toast.add({ severity: 'success', summary: 'Kullanıcı oluşturuldu', life: 3000 })
    }
    isDialogVisible.value = false
    await loadKullanicilar()
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'İşlem başarısız', life: 4000 })
  }
}

function confirmDelete(kullanici) {
  confirm.require({
    message: `"${kullanici.adSoyad}" kullanıcısını silmek istediğine emin misin? Bağlı talep/yorum kayıtları da silinecek.`,
    header: 'Silme onayı',
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: 'Sil',
    rejectLabel: 'Vazgeç',
    accept: async () => {
      try {
        await apiClient.delete(`/kullanicilar/${kullanici.id}`)
        toast.add({ severity: 'success', summary: 'Kullanıcı silindi', life: 3000 })
        await loadKullanicilar()
      } catch (err) {
        toast.add({ severity: 'error', summary: err.response?.data?.error || 'Silinemedi', life: 4000 })
      }
    },
  })
}

function openSifreDialog(kullanici) {
  sifreForm.value = { id: kullanici.id, yeniSifre: '' }
  isSifreDialogVisible.value = true
}

async function sifirlaSifre() {
  try {
    await apiClient.patch(`/kullanicilar/${sifreForm.value.id}/sifre-sifirla`, {
      yeniSifre: sifreForm.value.yeniSifre,
    })
    toast.add({ severity: 'success', summary: 'Şifre sıfırlandı', life: 3000 })
    isSifreDialogVisible.value = false
  } catch (err) {
    toast.add({ severity: 'error', summary: err.response?.data?.error || 'Sıfırlanamadı', life: 4000 })
  }
}
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h1>Kullanıcılar</h1>
        <p class="subtitle">Admin ve sakin hesaplarını yönet.</p>
      </div>
      <Button label="Yeni Kullanıcı" icon="pi pi-plus" @click="openCreateDialog" />
    </div>

    <Card class="table-card">
      <template #content>
        <DataTable :value="kullanicilar" :loading="isLoading" dataKey="id" stripedRows paginator :rows="10">
          <template #empty>
            <div class="empty-state">
              <span class="pi pi-users empty-icon"></span>
              <p>Henüz kullanıcı yok.</p>
            </div>
          </template>
          <Column header="Ad Soyad">
            <template #body="{ data }">
              <div class="person-cell">
                <Avatar :label="data.adSoyad.charAt(0)" shape="circle" size="normal" />
                <div>
                  <div>{{ data.adSoyad }}</div>
                  <div class="username">@{{ data.username }}</div>
                </div>
              </div>
            </template>
          </Column>
          <Column header="Rol">
            <template #body="{ data }">
              <Tag :severity="data.role === 'yonetici' ? 'info' : 'secondary'" :value="data.role === 'yonetici' ? 'Yönetici' : 'Sakin'" />
            </template>
          </Column>
          <Column header="Daire">
            <template #body="{ data }">
              {{ data.daire?.daireNo || '—' }}
            </template>
          </Column>
          <Column header="" style="width: 130px">
            <template #body="{ data }">
              <Button icon="pi pi-pencil" text rounded @click="openEditDialog(data)" />
              <Button icon="pi pi-key" text rounded severity="warn" @click="openSifreDialog(data)" />
              <Button icon="pi pi-trash" text rounded severity="danger" @click="confirmDelete(data)" />
            </template>
          </Column>
        </DataTable>
      </template>
    </Card>

    <Dialog
      v-model:visible="isDialogVisible"
      modal
      :header="isEditing ? 'Kullanıcıyı Düzenle' : 'Yeni Kullanıcı'"
      style="width: 420px"
    >
      <div class="form-field">
        <label for="adSoyad">Ad Soyad</label>
        <InputText id="adSoyad" v-model="form.adSoyad" fluid />
      </div>
      <div v-if="!isEditing" class="form-field">
        <label for="username">Kullanıcı Adı</label>
        <InputText id="username" v-model="form.username" fluid />
      </div>
      <div v-if="!isEditing" class="form-field">
        <label for="password">Şifre</label>
        <Password inputId="password" v-model="form.password" :feedback="false" toggleMask fluid />
      </div>
      <div class="form-field">
        <label for="role">Rol</label>
        <Select v-model="form.role" :options="rolSecenekleri" optionLabel="label" optionValue="value" fluid />
      </div>
      <div class="form-field">
        <label for="daireId">Daire ID (opsiyonel, admin için boş bırak)</label>
        <InputNumber inputId="daireId" v-model="form.daireId" :useGrouping="false" fluid />
      </div>

      <template #footer>
        <Button label="Vazgeç" severity="secondary" text @click="isDialogVisible = false" />
        <Button label="Kaydet" @click="saveKullanici" />
      </template>
    </Dialog>

    <Dialog v-model:visible="isSifreDialogVisible" modal header="Şifre Sıfırla" style="width: 380px">
      <div class="form-field">
        <label for="yeniSifre">Yeni Şifre</label>
        <Password inputId="yeniSifre" v-model="sifreForm.yeniSifre" :feedback="false" toggleMask fluid />
      </div>
      <template #footer>
        <Button label="Vazgeç" severity="secondary" text @click="isSifreDialogVisible = false" />
        <Button label="Sıfırla" @click="sifirlaSifre" />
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
.person-cell {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}
.username {
  font-size: 0.8rem;
  color: var(--text-muted);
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
.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 1rem;
}
</style>
