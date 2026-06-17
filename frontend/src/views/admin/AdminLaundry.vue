<template>
  <div class="page-wrapper">
    <div class="container">
      <!-- Page Header -->
      <div class="admin-header">
        <div>
          <h1 class="admin-title">Kelola Cabang</h1>
          <p class="admin-subtitle">Kelola semua cabang Arrow Laundry</p>
        </div>
        <button class="btn btn-primary" id="btn-tambah-cabang" @click="openCreate">
          + Tambah Cabang
        </button>
      </div>

      <!-- Alert -->
      <div v-if="alert.msg" class="alert" :class="alert.type === 'success' ? 'alert-success' : 'alert-error'" style="margin-bottom:1.5rem">
        {{ alert.msg }}
      </div>

      <!-- Loading -->
      <div v-if="loading" style="display:flex;flex-direction:column;gap:0.75rem">
        <div v-for="i in 4" :key="i" class="skeleton" style="height:60px;border-radius:8px;"></div>
      </div>

      <!-- Table -->
      <div v-else class="table-wrapper">
        <table class="table">
          <thead>
            <tr>
              <th>Nama Cabang</th>
              <th>Alamat</th>
              <th>Status</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="!laundries.length">
              <td colspan="4" style="text-align:center;padding:3rem;color:var(--color-text-muted)">
                Belum ada data cabang. Klik "Tambah Cabang" untuk mulai.
              </td>
            </tr>
            <tr v-for="item in laundries" :key="item.id">
              <td>
                <div class="td-name">
                  <img v-if="item.image_url" :src="item.image_url" class="td-thumb" :alt="item.name" />
                  <span v-else class="td-thumb-placeholder">🧺</span>
                  <span class="td-label">{{ item.name }}</span>
                </div>
              </td>
              <td style="color:var(--color-text-muted);font-size:0.875rem;max-width:260px">
                {{ item.address || '—' }}
              </td>
              <td>
                <span class="badge" :class="item.is_active ? 'badge-success' : 'badge-danger'">
                  {{ item.is_active ? 'Aktif' : 'Nonaktif' }}
                </span>
              </td>
              <td>
                <div style="display:flex;gap:0.5rem">
                  <button class="btn btn-outline btn-sm" @click="openEdit(item)">Edit</button>
                  <button class="btn btn-danger btn-sm" @click="confirmDelete(item)">Hapus</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ===== MODAL FORM ===== -->
    <Modal :show="showModal" :title="isEditing ? 'Edit Cabang' : 'Tambah Cabang Baru'" @close="closeModal">
      <form @submit.prevent="handleSubmit">
        <div class="form-group">
          <label class="form-label">Nama Cabang *</label>
          <input v-model="form.name" class="form-input" placeholder="cth: Arrow Laundry Sudirman" required />
        </div>
        <div class="form-group">
          <label class="form-label">Alamat</label>
          <textarea v-model="form.address" class="form-textarea" placeholder="Jl. Sudirman No. 10, Jakarta" rows="2"></textarea>
        </div>
        <div class="form-group">
          <label class="form-label">URL Foto (opsional)</label>
          <input v-model="form.image_url" class="form-input" placeholder="https://..." type="url" />
        </div>
        <div class="form-group">
          <label class="form-label">Status</label>
          <select v-model="form.is_active" class="form-select">
            <option :value="true">Aktif</option>
            <option :value="false">Nonaktif</option>
          </select>
        </div>

        <div v-if="formError" class="alert alert-error">{{ formError }}</div>
      </form>

      <template #footer>
        <button class="btn btn-ghost" @click="closeModal">Batal</button>
        <button class="btn btn-primary" @click="handleSubmit" :disabled="formLoading">
          {{ formLoading ? 'Menyimpan...' : (isEditing ? 'Simpan Perubahan' : 'Tambahkan') }}
        </button>
      </template>
    </Modal>

    <!-- ===== MODAL DELETE CONFIRM ===== -->
    <Modal :show="showDeleteModal" title="Hapus Cabang?" @close="showDeleteModal = false">
      <p style="color:var(--color-text-muted)">
        Yakin ingin menghapus cabang <strong style="color:var(--color-text)">{{ deleteTarget?.name }}</strong>?
        Data layanan di cabang ini juga akan terpengaruh.
      </p>
      <template #footer>
        <button class="btn btn-ghost" @click="showDeleteModal = false">Batal</button>
        <button class="btn btn-danger" @click="handleDelete" :disabled="formLoading">
          {{ formLoading ? 'Menghapus...' : 'Ya, Hapus' }}
        </button>
      </template>
    </Modal>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api/axios'
import Modal from '@/components/Modal.vue'

const laundries      = ref([])
const loading        = ref(true)
const showModal      = ref(false)
const showDeleteModal = ref(false)
const isEditing      = ref(false)
const editId         = ref(null)
const deleteTarget   = ref(null)
const formLoading    = ref(false)
const formError      = ref(null)
const alert          = ref({ msg: '', type: '' })

const defaultForm = () => ({ name: '', address: '', image_url: '', is_active: true })
const form = ref(defaultForm())

function showAlert(msg, type = 'success') {
  alert.value = { msg, type }
  setTimeout(() => { alert.value.msg = '' }, 3500)
}

async function fetchLaundries() {
  loading.value = true
  try {
    const res = await api.get('/api/laundries')
    laundries.value = res.data.data || []
  } catch {
    showAlert('Gagal memuat data cabang', 'error')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  isEditing.value = false
  editId.value    = null
  form.value      = defaultForm()
  formError.value = null
  showModal.value = true
}

function openEdit(item) {
  isEditing.value  = true
  editId.value     = item.id
  form.value       = { name: item.name, address: item.address, image_url: item.image_url, is_active: item.is_active }
  formError.value  = null
  showModal.value  = true
}

function closeModal() {
  showModal.value = false
  formError.value = null
}

async function handleSubmit() {
  if (!form.value.name.trim()) {
    formError.value = 'Nama cabang wajib diisi.'
    return
  }
  formError.value  = null
  formLoading.value = true
  try {
    if (isEditing.value) {
      await api.put(`/api/laundries/${editId.value}`, form.value)
      showAlert('Cabang berhasil diperbarui!')
    } else {
      await api.post('/api/laundries', form.value)
      showAlert('Cabang baru berhasil ditambahkan!')
    }
    closeModal()
    fetchLaundries()
  } catch (e) {
    formError.value = e.response?.data?.error || 'Terjadi kesalahan, coba lagi.'
  } finally {
    formLoading.value = false
  }
}

function confirmDelete(item) {
  deleteTarget.value  = item
  showDeleteModal.value = true
}

async function handleDelete() {
  formLoading.value = true
  try {
    await api.delete(`/api/laundries/${deleteTarget.value.id}`)
    showAlert('Cabang berhasil dihapus!')
    showDeleteModal.value = false
    fetchLaundries()
  } catch {
    showAlert('Gagal menghapus cabang.', 'error')
  } finally {
    formLoading.value = false
  }
}

onMounted(fetchLaundries)
</script>

<style scoped>
.admin-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 2rem;
  flex-wrap: wrap;
  gap: 1rem;
}

.admin-title {
  font-size: 1.75rem;
  font-weight: 800;
}

.admin-subtitle {
  color: var(--color-text-muted);
  margin-top: 0.25rem;
  font-size: 0.9rem;
}

.td-name {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.td-thumb {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  object-fit: cover;
  border: 1px solid var(--color-border);
  flex-shrink: 0;
}

.td-thumb-placeholder {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  background: var(--color-bg-input);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.2rem;
  flex-shrink: 0;
  border: 1px solid var(--color-border);
}

.td-label {
  font-weight: 600;
  font-size: 0.9rem;
}
</style>
