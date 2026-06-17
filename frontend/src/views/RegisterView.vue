<template>
  <div class="auth-page">
    <div class="auth-orb"></div>
    <div class="auth-container fade-in-up">
      <RouterLink to="/" class="auth-logo">
        <img
          src="https://abdlaz12.github.io/ArrowAsset/Logo/logo.png"
          alt="Arrow Laundry"
          class="auth-logo-img"
          @error="$event.target.style.display='none'"
        />
        <span class="auth-logo-text">Arrow <span class="gradient-text">Laundry</span></span>
      </RouterLink>

      <div class="auth-card card">
        <h1 class="auth-title">Buat Akun</h1>
        <p class="auth-subtitle">Daftarkan akun admin baru</p>

        <div v-if="error"   class="alert alert-error">{{ error }}</div>
        <div v-if="success" class="alert alert-success">{{ success }}</div>

        <form @submit.prevent="handleRegister">
          <div class="form-group">
            <label class="form-label" for="reg-email">Email</label>
            <input
              id="reg-email"
              v-model="form.email"
              type="email"
              class="form-input"
              placeholder="admin@arrowlaundry.com"
              required
              autocomplete="email"
            />
          </div>

          <div class="form-group">
            <label class="form-label" for="reg-password">Password</label>
            <div class="input-wrapper">
              <input
                id="reg-password"
                v-model="form.password"
                :type="showPass ? 'text' : 'password'"
                class="form-input"
                placeholder="Minimal 6 karakter"
                required
                minlength="6"
                autocomplete="new-password"
              />
              <button type="button" class="eye-btn" @click="showPass = !showPass">
                {{ showPass ? '🙈' : '👁️' }}
              </button>
            </div>
            <span class="form-hint" :class="{ 'hint-ok': form.password.length >= 6 }">
              {{ form.password.length < 6 ? `${6 - form.password.length} karakter lagi` : '✓ Password cukup kuat' }}
            </span>
          </div>

          <button
            type="submit"
            class="btn btn-primary"
            style="width:100%;justify-content:center;margin-top:0.5rem"
            :disabled="loading || form.password.length < 6"
          >
            <span v-if="loading">⏳ Mendaftar...</span>
            <span v-else>Daftar Sekarang →</span>
          </button>
        </form>

        <div class="divider"></div>

        <p class="auth-switch">
          Sudah punya akun?
          <RouterLink to="/login" class="auth-link">Masuk di sini</RouterLink>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth    = useAuthStore()
const router  = useRouter()

const form     = ref({ email: '', password: '' })
const loading  = ref(false)
const error    = ref(null)
const success  = ref(null)
const showPass = ref(false)

async function handleRegister() {
  error.value   = null
  success.value = null
  loading.value = true
  try {
    await auth.register(form.value.email, form.value.password)
    success.value = 'Akun berhasil dibuat! Mengalihkan ke login...'
    setTimeout(() => router.push('/login'), 1800)
  } catch (e) {
    error.value = e.response?.data?.error || 'Registrasi gagal. Coba lagi.'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem 1rem;
  position: relative;
  overflow: hidden;
  background: var(--color-bg);
}

.auth-orb {
  position: absolute;
  width: 600px;
  height: 600px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(52, 225, 8, 0.15), rgba(0, 212, 170, 0.1), transparent);
  filter: blur(120px);
  opacity: 1;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
  animation: pulse-glow 4s ease-in-out infinite;
}

@keyframes pulse-glow {
  0%, 100% { opacity: 0.5; transform: translate(-50%, -50%) scale(1); }
  50% { opacity: 0.8; transform: translate(-50%, -50%) scale(1.1); }
}

.auth-container {
  width: 100%;
  max-width: 440px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1.5rem;
}

.auth-logo {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  color: var(--color-text);
  text-decoration: none;
}

.auth-logo-img {
  height: 44px;
  width: auto;
  object-fit: contain;
  filter: drop-shadow(0 0 10px rgba(52, 225, 8, 0.5));
}

.auth-logo-text {
  font-size: 1.3rem;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.auth-card {
  width: 100%;
  padding: 2rem;
}

.auth-title {
  font-size: 1.6rem;
  font-weight: 800;
  margin-bottom: 0.3rem;
}

.auth-subtitle {
  color: var(--color-text-muted);
  font-size: 0.9rem;
  margin-bottom: 1.5rem;
}

.input-wrapper {
  position: relative;
}

.input-wrapper .form-input {
  padding-right: 3rem;
}

.eye-btn {
  position: absolute;
  right: 0.75rem;
  top: 50%;
  transform: translateY(-50%);
  background: none;
  border: none;
  cursor: pointer;
  font-size: 1rem;
  padding: 0;
  line-height: 1;
}

.form-hint {
  font-size: 0.78rem;
  color: var(--color-text-muted);
  margin-top: 0.25rem;
}

.hint-ok {
  color: var(--color-success);
}

.auth-switch {
  text-align: center;
  font-size: 0.875rem;
  color: var(--color-text-muted);
}

.auth-link {
  color: var(--color-primary);
  font-weight: 600;
  margin-left: 0.25rem;
}

.auth-link:hover {
  text-decoration: underline;
}

/* ===== RESPONSIVE ===== */
@media (max-width: 430px) {
  .auth-page {
    padding: 1.25rem 0.75rem;
  }

  .auth-container {
    gap: 1.1rem;
  }

  .auth-logo-img {
    height: 38px;
  }

  .auth-logo-text {
    font-size: 1.1rem;
  }

  .auth-card {
    padding: 1.75rem 1.25rem;
  }

  .auth-title {
    font-size: 1.35rem;
  }

  .auth-subtitle {
    font-size: 0.85rem;
  }

  /* Touch-friendly inputs */
  .form-input {
    padding: 0.85rem 1rem;
    font-size: 1rem;
  }

  .btn-primary {
    padding: 0.85rem 1rem;
    font-size: 0.95rem;
    min-height: 48px;
  }

  .form-hint {
    font-size: 0.75rem;
  }
}
</style>
