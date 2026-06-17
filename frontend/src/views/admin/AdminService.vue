<template>
  <div class="page-wrapper">
    <div class="container">
      <!-- Page Header -->
      <div class="admin-header">
        <div>
          <h1 class="admin-title">Kelola Layanan</h1>
          <p class="admin-subtitle">Kelola layanan & harga per cabang Arrow Laundry</p>
        </div>
      </div>

      <!-- Alert -->
      <div v-if="alert.msg" class="alert" :class="alert.type === 'success' ? 'alert-success' : 'alert-error'" style="margin-bottom:1.5rem">
        {{ alert.msg }}
      </div>

      <!-- Pilih Cabang -->
      <div class="branch-selector card" style="margin-bottom:2rem">
        <div class="branch-selector-inner">
          <div>
            <p class="form-label" style="margin-bottom:0.35rem">Pilih Cabang</p>
            <select
              id="select-cabang"
              v-model="selectedLaundryId"
              class="form-select branch-select"
              @change="fetchServices"
            >
              <option value="" disabled>-- Pilih cabang --</option>
              <option v-for="l in laundries" :key="l.id" :value="l.id">{{ l.name }}</option>
            </select>
          </div>
          <button
            v-if="selectedLaundryId"
            class="btn btn-primary"
            id="btn-tambah-layanan"
            @click="openCreate"
          >
            + Tambah Layanan
          </button>
        </div>
      </div>

      <!-- Belum pilih cabang -->
      <div v-if="!selectedLaundryId" class="empty-state">
        <span class="icon">👆</span>
        <h3>Pilih cabang terlebih dahulu</h3>
        <p>Pilih cabang di atas untuk melihat dan mengelola layanannya</p>
      </div>

      <!-- Loading services -->
      <div v-else-if="loadingServices" style="display:flex;flex-direction:column;gap:0.75rem">
        <div v-for="i in 3" :key="i" class="skeleton" style="height:60px;border-radius:8px;"></div>
      </div>

      <!-- Tabel services -->
      <div v-else class="table-wrapper">
        <table class="table">
          <thead>
            <tr>
              <th>Nama Layanan</th>
              <th>Harga</th>
              <th>Satuan</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="!services.length">
              <td colspan="4" style="text-align:center;padding:3rem;color:var(--color-text-muted)">
                Belum ada layanan di cabang ini. Klik "+ Tambah Layanan".
              </td>
            </tr>
            <tr v-for="svc in services" :key="svc.id">
              <td style="font-weight:600">{{ svc.service_name }}</td>
              <td>
                <span class="price-tag">Rp {{ svc.price.toLocaleString('id-ID') }}</span>
              </td>
              <td>
                <span class="badge badge-primary">{{ svc.unit }}</span>
              </td>
              <td>
                <button class="btn btn-danger btn-sm" @click="confirmDelete(svc)">Hapus</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ===== MODAL TAMBAH LAYANAN ===== -->
    <Modal :show="showModal" title="Tambah Layanan Baru" @close="closeModal">
      <form @submit.prevent="handleSubmit">
        <div class="form-group">
          <label class="form-label">Nama Layanan *</label>
          <input
            v-model="form.service_name"
            class="form-input"
            placeholder="cth: Cuci Kiloan, Cuci Sepatu"
            required
          />
        </div>
        <div class="form-group">
          <label class="form-label">Harga (Rp) *</label>
          <input
            v-model.number="form.price"
            class="form-input"
            type="number"
            min="0"
            placeholder="cth: 7000"
            required
          />
          <span v-if="form.price" class="form-hint" style="color:var(--color-success)">
            Rp {{ Number(form.price).toLocaleString('id-ID') }}
          </span>
        </div>
        <div class="form-group">
          <label class="form-label">Satuan *</label>
          <select v-model="form.unit" class="form-select" required>
            <option value="" disabled>-- Pilih satuan --</option>
            <option value="kg">kg (kilogram)</option>
            <option value="pasang">pasang</option>
            <option value="pcs">pcs (pieces)</option>
            <option value="set">set</option>
            <option value="lembar">lembar</option>
          </select>
        </div>
        <div v-if="formError" class="alert alert-error">{{ formError }}</div>
      </form>
      <template #footer>
        <button class="btn btn-ghost" @click="closeModal">Batal</button>
        <button class="btn btn-primary" @click="handleSubmit" :disabled="formLoading">
          {{ formLoading ? 'Menyimpan...' : 'Tambahkan' }}
        </button>
      </template>
    </Modal>

    <!-- ===== MODAL DELETE CONFIRM ===== -->
    <Modal :show="showDeleteModal" title="Hapus Layanan?" @close="showDeleteModal = false">
      <p style="color:var(--color-text-muted)">
        Yakin ingin menghapus layanan <strong style="color:var(--color-text)">{{ deleteTarget?.service_name }}</strong>?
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

const laundries        = ref([])
const services         = ref([])
const selectedLaundryId = ref('')
const loadingServices  = ref(false)
const showModal        = ref(false)
const showDeleteModal  = ref(false)
const deleteTarget     = ref(null)
const formLoading      = ref(false)
const formError        = ref(null)
const alert            = ref({ msg: '', type: '' })

const defaultForm = () => ({ service_name: '', price: '', unit: '', laundry_id: '' })
const form = ref(defaultForm())

function showAlert(msg, type = 'success') {
  alert.value = { msg, type }
  setTimeout(() => { alert.value.msg = '' }, 3500)
}

async function fetchLaundries() {
  try {
    const res = await api.get('/api/laundries')
    laundries.value = res.data.data || []
  } catch {
    showAlert('Gagal memuat daftar cabang', 'error')
  }
}

async function fetchServices() {
  if (!selectedLaundryId.value) return
  loadingServices.value = true
  try {
    const res = await api.get(`/api/laundries/${selectedLaundryId.value}/services`)
    services.value = res.data.data || []
  } catch {
    showAlert('Gagal memuat layanan', 'error')
  } finally {
    loadingServices.value = false
  }
}

function openCreate() {
  form.value      = { ...defaultForm(), laundry_id: selectedLaundryId.value }
  formError.value = null
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  formError.value = null
}

async function handleSubmit() {
  if (!form.value.service_name.trim() || !form.value.price || !form.value.unit) {
    formError.value = 'Semua field wajib diisi.'
    return
  }
  formError.value   = null
  formLoading.value = true
  try {
    await api.post('/api/services', { ...form.value, laundry_id: selectedLaundryId.value })
    showAlert('Layanan berhasil ditambahkan!')
    closeModal()
    fetchServices()
  } catch (e) {
    formError.value = e.response?.data?.error || 'Terjadi kesalahan, coba lagi.'
  } finally {
    formLoading.value = false
  }
}

function confirmDelete(svc) {
  deleteTarget.value    = svc
  showDeleteModal.value = true
}

async function handleDelete() {
  formLoading.value = true
  try {
    await api.delete(`/api/services/${deleteTarget.value.id}`)
    showAlert('Layanan berhasil dihapus!')
    showDeleteModal.value = false
    fetchServices()
  } catch {
    showAlert('Gagal menghapus layanan.', 'error')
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

.branch-selector-inner {
  display: flex;
  align-items: flex-end;
  gap: 1.25rem;
  flex-wrap: wrap;
}

.branch-select {
  min-width: 280px;
}

.price-tag {
  font-weight: 700;
  color: var(--color-success);
}

.form-hint {
  font-size: 0.78rem;
  margin-top: 0.25rem;
  display: block;
}
</style>
