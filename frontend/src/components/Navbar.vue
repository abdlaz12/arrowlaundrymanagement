<template>
  <nav class="navbar" :class="{ scrolled: isScrolled }">
    <div class="container navbar-inner">
      <!-- Logo -->
      <RouterLink to="/" class="nav-logo">
        <img
          src="https://abdlaz12.github.io/ArrowAsset/Logo/logo.png"
          alt="Arrow Laundry"
          class="logo-img"
          @error="logoError = true"
        />
        <span v-if="logoError" class="logo-fallback">
          <span class="logo-arrow">➤</span>
          <span class="logo-text">Arrow <span class="gradient-text">Laundry</span></span>
        </span>
      </RouterLink>

      <!-- Desktop Links -->
      <div class="nav-links">
        <a href="#hero" class="nav-link" @click.prevent="scrollTo('hero')">Beranda</a>
        <a href="#about" class="nav-link" @click.prevent="scrollTo('about')">Tentang</a>
        <a href="#laundries" class="nav-link" @click.prevent="scrollTo('laundries')">Cabang</a>
        <a href="#contact" class="nav-link" @click.prevent="scrollTo('contact')">Kontak</a>
        <template v-if="auth.isLoggedIn">
          <RouterLink to="/admin/laundries" class="nav-link">Kelola Cabang</RouterLink>
          <RouterLink to="/admin/services" class="nav-link">Kelola Layanan</RouterLink>
          <button class="btn btn-outline btn-sm" @click="handleLogout">Logout</button>
        </template>
        <template v-else>
          <RouterLink to="/login" class="btn btn-primary btn-sm">Login Admin</RouterLink>
        </template>
      </div>

      <!-- Mobile toggle -->
      <button class="hamburger" @click="menuOpen = !menuOpen" aria-label="Menu">
        <span :class="{ open: menuOpen }"></span>
        <span :class="{ open: menuOpen }"></span>
        <span :class="{ open: menuOpen }"></span>
      </button>
    </div>

    <!-- Mobile Menu -->
    <Transition name="mobile-slide">
      <div class="mobile-menu" v-if="menuOpen">
        <a class="mobile-link" @click="scrollTo('hero'); menuOpen = false">Beranda</a>
        <a class="mobile-link" @click="scrollTo('about'); menuOpen = false">Tentang</a>
        <a class="mobile-link" @click="scrollTo('laundries'); menuOpen = false">Cabang</a>
        <a class="mobile-link" @click="scrollTo('contact'); menuOpen = false">Kontak</a>
        <template v-if="auth.isLoggedIn">
          <RouterLink to="/admin/laundries" class="mobile-link" @click="menuOpen = false">Kelola Cabang</RouterLink>
          <RouterLink to="/admin/services" class="mobile-link" @click="menuOpen = false">Kelola Layanan</RouterLink>
          <button class="btn btn-danger btn-sm" style="margin: 0.5rem 1.5rem;" @click="handleLogout">Logout</button>
        </template>
        <template v-else>
          <RouterLink to="/login" class="mobile-link" @click="menuOpen = false">Login Admin</RouterLink>
        </template>
      </div>
    </Transition>
  </nav>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth     = useAuthStore()
const router   = useRouter()
const isScrolled = ref(false)
const menuOpen   = ref(false)
const logoError  = ref(false)

function handleLogout() {
  auth.logout()
  menuOpen.value = false
  router.push('/login')
}

function onScroll() {
  isScrolled.value = window.scrollY > 30
}

function scrollTo(id) {
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth' })
}

onMounted(()  => window.addEventListener('scroll', onScroll))
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<style scoped>
.navbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
  transition: var(--transition-slow);
  padding: 1rem 0;
  background: rgba(248, 250, 248, 0.85);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-bottom: 1px solid rgba(224, 234, 208, 0.6);
}

.navbar.scrolled {
  background: rgba(255, 255, 255, 0.96);
  backdrop-filter: blur(24px);
  -webkit-backdrop-filter: blur(24px);
  border-bottom: 1px solid var(--color-border);
  padding: 0.65rem 0;
  box-shadow: var(--shadow-navbar);
}

.navbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.nav-logo {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  text-decoration: none;
}

.logo-img {
  height: 42px;
  width: auto;
  object-fit: contain;
  filter: drop-shadow(0 0 10px rgba(52, 225, 8, 0.4));
  transition: var(--transition);
}

.logo-img:hover {
  filter: drop-shadow(0 0 16px rgba(52, 225, 8, 0.7));
  transform: scale(1.05);
}

.logo-fallback {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.logo-arrow {
  font-size: 1.4rem;
  color: var(--color-primary);
  filter: drop-shadow(0 0 8px var(--color-primary));
}

.logo-text {
  font-size: 1.2rem;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 1.2rem;
}

.nav-link {
  color: var(--color-text-muted);
  font-size: 0.88rem;
  font-weight: 500;
  transition: var(--transition);
  padding: 0.3rem 0;
  position: relative;
  cursor: pointer;
}

.nav-link::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  width: 0;
  height: 2px;
  background: var(--color-primary);
  border-radius: var(--radius-full);
  transition: width 0.3s ease;
}

.nav-link:hover,
.nav-link.router-link-active {
  color: var(--color-primary);
}

.nav-link:hover::after,
.nav-link.router-link-active::after {
  width: 100%;
}

/* Hamburger */
.hamburger {
  display: none;
  flex-direction: column;
  gap: 5px;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0.4rem;
}

.hamburger span {
  display: block;
  width: 24px;
  height: 2px;
  background: var(--color-text);
  border-radius: 2px;
  transition: all 0.3s ease;
  transform-origin: center;
}

.hamburger span.open:nth-child(1) {
  transform: translateY(7px) rotate(45deg);
}

.hamburger span.open:nth-child(2) {
  opacity: 0;
  transform: scaleX(0);
}

.hamburger span.open:nth-child(3) {
  transform: translateY(-7px) rotate(-45deg);
}

/* Mobile Menu */
.mobile-menu {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  padding: 0.75rem 0 1.25rem;
  background: rgba(255, 255, 255, 0.98);
  backdrop-filter: blur(20px);
  border-top: 1px solid var(--color-border);
  box-shadow: 0 8px 20px rgba(0,0,0,0.08);
}

.mobile-slide-enter-active,
.mobile-slide-leave-active {
  transition: all 0.3s ease;
  overflow: hidden;
}

.mobile-slide-enter-from,
.mobile-slide-leave-to {
  opacity: 0;
  max-height: 0;
}

.mobile-slide-enter-to,
.mobile-slide-leave-from {
  opacity: 1;
  max-height: 400px;
}

.mobile-link {
  padding: 0.85rem 1.75rem;
  color: var(--color-text-muted);
  font-weight: 500;
  font-size: 0.95rem;
  transition: var(--transition);
  cursor: pointer;
  border-left: 3px solid transparent;
}

.mobile-link:hover {
  color: var(--color-primary);
  background: var(--color-primary-light);
  border-left-color: var(--color-primary);
}

@media (max-width: 900px) {
  .nav-links  { display: none; }
  .hamburger  { display: flex; }
}

/* Mobile logo sizing */
@media (max-width: 430px) {
  .logo-img {
    height: 34px;
  }

  .logo-text {
    font-size: 1rem;
  }

  .navbar {
    padding: 0.75rem 0;
  }

  .navbar.scrolled {
    padding: 0.5rem 0;
  }

  /* Bigger touch targets for mobile menu */
  .mobile-link {
    padding: 1rem 1.25rem;
    font-size: 0.92rem;
  }

  /* Mobile menu buttons */
  .mobile-menu .btn {
    margin: 0.5rem 1.25rem;
    width: calc(100% - 2.5rem);
    justify-content: center;
  }
}

</style>
