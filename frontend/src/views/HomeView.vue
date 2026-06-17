<template>
  <div>
    <!-- ===== HERO SECTION with Image Slider ===== -->
    <section class="hero" id="hero">
      <!-- Slider -->
      <div class="hero-slider">
        <TransitionGroup name="slide-fade" tag="div" class="slides-container">
          <img
            v-for="(slide, i) in slides"
            :key="slide"
            v-show="currentSlide === i"
            :src="slide"
            :alt="`Arrow Laundry Slide ${i + 1}`"
            class="slide-img"
          />
        </TransitionGroup>

        <!-- Overlay -->
        <div class="hero-overlay"></div>

        <!-- Progress bar -->
        <div class="progress-bar-container">
          <div class="progress-bar" :style="{ width: progress + '%' }"></div>
        </div>

        <!-- Dots navigation -->
        <div class="hero-dots">
          <button
            v-for="(_, i) in slides"
            :key="i"
            class="dot"
            :class="{ active: currentSlide === i }"
            @click="goToSlide(i)"
            :aria-label="`Slide ${i + 1}`"
          ></button>
        </div>

        <!-- Slider Controls -->
        <button class="slider-btn slider-prev" @click="prevSlide" aria-label="Previous">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M15 18l-6-6 6-6"/>
          </svg>
        </button>
        <button class="slider-btn slider-next" @click="nextSlide" aria-label="Next">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M9 18l6-6-6-6"/>
          </svg>
        </button>
      </div>

      <!-- Hero Text Content -->
      <div class="hero-content container">
        <div class="hero-badge fade-in-up">
          <span class="badge-dot"></span>
          Layanan Laundry Terpercaya #1
        </div>
        <h1 class="hero-title fade-in-up" style="animation-delay:0.1s">
          LET'S MAKE YOU<br />
          <span class="gradient-text">FRESHER THAN EVER</span>
        </h1>
        <p class="hero-desc fade-in-up" style="animation-delay:0.2s">
          Arrow Laundry hadir sebagai solusi terbaik untuk kebutuhan laundry Anda.
          Cepat, bersih, dan terpercaya — dari baju hingga tas dan sepatu.
        </p>
        <div class="hero-cta fade-in-up" style="animation-delay:0.3s">
          <a @click.prevent="scrollTo('laundries')" href="#laundries" class="btn btn-primary btn-lg">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>
            Lihat Cabang Kami
          </a>
          <a @click.prevent="scrollTo('about')" href="#about" class="btn btn-outline btn-lg">Tentang Kami</a>
        </div>

        <!-- Stats Row -->
        <div class="hero-stats fade-in-up" style="animation-delay:0.4s">
          <div class="stat-item">
            <span class="stat-number gradient-text">{{ stats.laundries }}+</span>
            <span class="stat-label">Cabang Aktif</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number gradient-text">{{ stats.services }}+</span>
            <span class="stat-label">Jenis Layanan</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number gradient-text">100%</span>
            <span class="stat-label">Kepuasan Pelanggan</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number gradient-text">24H</span>
            <span class="stat-label">Selesai Proses</span>
          </div>
        </div>
      </div>
    </section>

    <!-- ===== FEATURES SECTION ===== -->
    <section class="section features-section">
      <div class="container">
        <div class="section-header">
          <div class="tag">Keunggulan Kami</div>
          <h2>Kenapa Pilih <span class="gradient-text">Arrow?</span></h2>
          <p>Kami hadir dengan standar kualitas tinggi dan komitmen pelayanan terbaik</p>
          <div class="gradient-line"></div>
        </div>
        <div class="features-grid">
          <div v-for="(f, idx) in features" :key="f.title" class="feature-card">
            <div class="feature-num-wrap">
              <span class="feature-num">{{ String(idx + 1).padStart(2, '0') }}</span>
            </div>
            <div class="feature-content">
              <h3>{{ f.title }}</h3>
              <p>{{ f.desc }}</p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ===== ABOUT SECTION ===== -->
    <section class="section about-section" id="about">
      <div class="container about-inner">
        <div class="about-left fade-in-up">
          <div class="tag">Tentang Kami</div>
          <h2>
            <strong>LET'S MAKE YOU</strong><br />
            <span class="gradient-text">FRESHER THAN EVER</span>
          </h2>
          <p>
            <strong style="color: var(--color-primary)">Arrow Laundry</strong>
            hadir sebagai solusi terbaik untuk kebutuhan laundry Anda. Dikenal karena kecepatannya,
            Arrow Laundry menjamin proses pencucian yang efisien tanpa mengurangi kualitas.
          </p>
          <p style="margin-top: 1rem; color: var(--color-text-muted)">
            Layanan kami mencakup berbagai jenis laundry seperti baju, tas, sepatu, dan lainnya,
            semua ditangani secara profesional. Tak hanya itu, Arrow Laundry juga menyediakan
            layanan antar-jemput gratis untuk kemudahan ekstra pelanggan setia kami.
          </p>
          <div class="about-chips">
            <span class="chip" v-for="chip in aboutChips" :key="chip">{{ chip }}</span>
          </div>
          <div class="about-cta">
            <a @click.prevent="scrollTo('laundries')" href="#laundries" class="btn btn-primary">
              Temukan Cabang Kami →
            </a>
          </div>
        </div>
        <div class="about-right">
          <div class="about-img-wrap">
            <img
              src="https://abdlaz12.github.io/ArrowAsset/Img/poster2.png"
              alt="Arrow Laundry"
              class="about-img"
              @error="$event.target.style.display='none'"
            />
            <div class="about-img-badge">
              <span class="badge-number">5★</span>
              <span class="badge-text">Rating Pelanggan</span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ===== LAUNDRIES SECTION ===== -->
    <section class="section" id="laundries">
      <div class="container">
        <div class="section-header">
          <div class="tag">Jaringan Kami</div>
          <h2>Cabang <span class="gradient-text">Arrow Laundry</span></h2>
          <p>Temukan cabang terdekat dan layanan terbaik untuk Anda</p>
          <div class="gradient-line"></div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="grid-cards">
          <div v-for="i in 3" :key="i" class="skeleton" style="height:360px;"></div>
        </div>

        <!-- Error -->
        <div v-else-if="error" class="alert alert-error" style="max-width:520px;margin:0 auto;">
          {{ error }}
        </div>

        <!-- Empty -->
        <div v-else-if="!laundries.length" class="empty-state">
          <svg viewBox="0 0 24 24" width="48" height="48" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M2 12h20M2 12l2 10h16l2-10M12 2v10M6 12l6 6 6-6"/></svg>
          <h3>Belum ada cabang tersedia</h3>
          <p>Cabang akan segera hadir di kota Anda</p>
        </div>

        <!-- Cards -->
        <div v-else class="grid-cards">
          <LaundryCard
            v-for="laundry in laundries"
            :key="laundry.id"
            :laundry="laundry"
            class="fade-in-up"
          />
        </div>
      </div>
    </section>

    <!-- ===== WHY US / CTA SECTION ===== -->
    <section class="section cta-section">
      <div class="container">
        <div class="cta-card">
          <div class="cta-glow"></div>
          <div class="cta-content">
            <h2>Siap Merasakan <span class="gradient-text">Kesegaran?</span></h2>
            <p>Hubungi kami sekarang atau temukan cabang Arrow Laundry terdekat dari Anda</p>
            <div class="cta-buttons">
              <a @click.prevent="scrollTo('contact')" href="#contact" class="btn btn-primary btn-lg">Hubungi Sekarang</a>
              <a @click.prevent="scrollTo('laundries')" href="#laundries" class="btn btn-outline btn-lg">Lihat Cabang</a>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ===== CONTACT SECTION ===== -->
    <section class="section contact-section" id="contact">
      <div class="container">
        <div class="section-header">
          <div class="tag">Hubungi Kami</div>
          <h2>Ada <span class="gradient-text">Pertanyaan?</span></h2>
          <p>Tim kami siap membantu Anda 7 hari seminggu</p>
          <div class="gradient-line"></div>
        </div>
          <div class="contact-grid">
            <div class="contact-card" v-for="c in contactItems" :key="c.title">
              <div class="contact-icon">
                <svg v-if="c.svgPath" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                  <path v-for="(d, i) in c.svgPath" :key="i" :d="d" />
                  <circle v-if="c.svgCircle" :cx="c.svgCircle[0]" :cy="c.svgCircle[1]" :r="c.svgCircle[2]" />
                </svg>
              </div>
              <h3>{{ c.title }}</h3>
              <p>{{ c.value }}</p>
            </div>
          </div>
      </div>
    </section>

    <!-- ===== FOOTER ===== -->
    <footer class="footer">
      <div class="container footer-inner">
        <div class="footer-brand">
          <img
            src="https://abdlaz12.github.io/ArrowAsset/Logo/logo.png"
            alt="Arrow Laundry"
            class="footer-logo"
            @error="$event.target.style.display='none'"
          />
          <div class="footer-brand-text">
            <span class="footer-name">Arrow <span class="gradient-text">Laundry</span></span>
            <span class="footer-tagline">Fresher Than Ever</span>
          </div>
        </div>
        <div class="footer-links">
          <a @click.prevent="scrollTo('hero')" href="#hero" class="footer-link">Beranda</a>
          <a @click.prevent="scrollTo('about')" href="#about" class="footer-link">Tentang</a>
          <a @click.prevent="scrollTo('laundries')" href="#laundries" class="footer-link">Cabang</a>
          <a @click.prevent="scrollTo('contact')" href="#contact" class="footer-link">Kontak</a>
        </div>
        <p class="footer-copy">© 2024 Arrow Laundry. Semua hak dilindungi.</p>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import api from '@/api/axios'
import LaundryCard from '@/components/LaundryCard.vue'

const laundries = ref([])
const loading   = ref(true)
const error     = ref(null)
const stats     = ref({ laundries: 0, services: 0 })

// Slider
const slides = [
  'https://abdlaz12.github.io/ArrowAsset/Img/slider_1.png',
  'https://abdlaz12.github.io/ArrowAsset/Img/slider_2.png',
  'https://abdlaz12.github.io/ArrowAsset/Img/slider_3.png',
]
const currentSlide = ref(0)
const progress     = ref(0)
let sliderTimer    = null
let progressTimer  = null
const SLIDE_DURATION = 5000

function startProgress() {
  progress.value = 0
  clearInterval(progressTimer)
  const step = 100 / (SLIDE_DURATION / 50)
  progressTimer = setInterval(() => {
    progress.value = Math.min(progress.value + step, 100)
  }, 50)
}

function goToSlide(i) {
  currentSlide.value = i
  startProgress()
  resetTimer()
}

function nextSlide() {
  currentSlide.value = (currentSlide.value + 1) % slides.length
  startProgress()
  resetTimer()
}

function prevSlide() {
  currentSlide.value = (currentSlide.value - 1 + slides.length) % slides.length
  startProgress()
  resetTimer()
}

function resetTimer() {
  clearInterval(sliderTimer)
  sliderTimer = setInterval(nextSlide, SLIDE_DURATION)
}

function scrollTo(id) {
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth' })
}

const features = [
  {
    title: 'Cepat & Tepat Waktu',
    desc: 'Proses laundry selesai dalam 24 jam dengan layanan antar-jemput gratis ke pintu rumah Anda.'
  },
  {
    title: 'Bersih Maksimal',
    desc: 'Menggunakan deterjen premium dan mesin modern untuk hasil cucian yang bersih dan wangi.'
  },
  {
    title: 'Harga Terjangkau',
    desc: 'Paket harga transparan dan terjangkau, tidak ada biaya tersembunyi untuk semua layanan.'
  },
  {
    title: 'Aman & Terjamin',
    desc: 'Setiap cucian diasuransikan, kami bertanggung jawab penuh atas pakaian Anda.'
  },
  {
    title: 'Antar-Jemput Gratis',
    desc: 'Layanan jemput dan antar cucian langsung ke lokasi Anda tanpa biaya tambahan.'
  },
  {
    title: 'Mudah Ditemukan',
    desc: 'Banyak cabang di berbagai kota, temukan yang terdekat dari lokasi Anda sekarang.'
  },
]

const aboutChips = [
  'Antar-Jemput Gratis',
  'Garansi Kualitas',
  'Tim Profesional',
  'Proses Cepat 24 Jam',
]

const contactItems = [
  {
    title: 'Alamat',
    value: 'Jl. Laundry Bersih No. 1, Jakarta Selatan',
    svgPath: ['M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z'],
    svgCircle: [12, 10, 3]
  },
  {
    title: 'Telepon',
    value: '+62 812-3456-7890',
    svgPath: ['M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07A19.5 19.5 0 0 1 4.69 12 19.79 19.79 0 0 1 1.63 3.18 2 2 0 0 1 3.6 1h3a2 2 0 0 1 2 1.72c.127.96.361 1.903.7 2.81a2 2 0 0 1-.45 2.11L7.91 8.09a16 16 0 0 0 6 6l.91-.91a2 2 0 0 1 2.11-.45c.907.339 1.85.573 2.81.7A2 2 0 0 1 22 16.92z'],
  },
  {
    title: 'Email',
    value: 'hello@arrowlaundry.id',
    svgPath: ['M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z', 'M22 6l-10 7L2 6'],
  },
  {
    title: 'Jam Operasional',
    value: 'Senin – Minggu, 07.00 – 21.00 WIB',
    svgPath: ['M12 22c5.523 0 10-4.477 10-10S17.523 2 12 2 2 6.477 2 12s4.477 10 10 10z', 'M12 6v6l4 2'],
  },
]

async function fetchLaundries() {
  try {
    loading.value = true
    const res = await api.get('/api/laundries')
    laundries.value = res.data.data || []
    stats.value.laundries = laundries.value.length
    stats.value.services  = laundries.value.reduce((acc, l) => acc + (l.services?.length || 0), 0)
  } catch (e) {
    error.value = 'Gagal memuat data cabang. Pastikan backend sedang berjalan.'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchLaundries()
  startProgress()
  resetTimer()
})

onUnmounted(() => {
  clearInterval(sliderTimer)
  clearInterval(progressTimer)
})
</script>

<style scoped>
/* ===== HERO ===== */
.hero {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: flex-end;
  overflow: hidden;
}

.hero-slider {
  position: absolute;
  inset: 0;
}

.slides-container {
  width: 100%;
  height: 100%;
  position: relative;
}

.slide-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center;
  transition: opacity 0.8s ease;
}

.hero-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    135deg,
    rgba(248, 250, 248, 0.75) 0%,
    rgba(248, 250, 248, 0.5) 55%,
    rgba(248, 250, 248, 0.15) 100%
  );
  z-index: 1;
}

/* Progress bar */
.progress-bar-container {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: rgba(255,255,255,0.1);
  z-index: 10;
}

.progress-bar {
  height: 100%;
  background: linear-gradient(90deg, var(--color-primary), var(--color-accent));
  transition: width 0.1s linear;
}

/* Dots */
.hero-dots {
  position: absolute;
  bottom: 2rem;
  right: 2rem;
  display: flex;
  gap: 0.6rem;
  z-index: 10;
}

.dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid rgba(255,255,255,0.5);
  background: transparent;
  cursor: pointer;
  transition: all 0.3s ease;
  padding: 0;
}

.dot.active {
  background: var(--color-primary);
  border-color: var(--color-primary);
  transform: scale(1.3);
  box-shadow: 0 0 10px var(--color-primary);
}

/* Slider Buttons */
.slider-btn {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  z-index: 10;
  background: rgba(10, 15, 10, 0.5);
  border: 1px solid rgba(52, 225, 8, 0.3);
  border-radius: 50%;
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: white;
  transition: var(--transition);
  backdrop-filter: blur(8px);
}

.slider-btn:hover {
  background: var(--color-primary);
  color: #0a0f0a;
  border-color: var(--color-primary);
  box-shadow: 0 0 20px var(--color-primary-glow);
}

.slider-btn svg {
  width: 18px;
  height: 18px;
}

.slider-prev { left: 1.5rem; }
.slider-next { right: 1.5rem; }

/* Slide transition */
.slide-fade-enter-active,
.slide-fade-leave-active {
  transition: opacity 0.8s ease;
}

.slide-fade-enter-from,
.slide-fade-leave-to {
  opacity: 0;
}

/* Hero Content */
.hero-content {
  position: relative;
  z-index: 2;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1.5rem;
  padding-top: 7rem;
  padding-bottom: 6rem;
  max-width: 800px;
}

.hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.4rem 1.2rem;
  background: rgba(42, 184, 0, 0.12);
  border: 1px solid rgba(42, 184, 0, 0.35);
  border-radius: var(--radius-full);
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--color-primary-dark);
  letter-spacing: 0.02em;
}

.badge-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--color-primary);
  box-shadow: 0 0 8px var(--color-primary);
  animation: pulse-glow 2s ease-in-out infinite;
}

.hero-title {
  font-size: clamp(2.8rem, 7vw, 5rem);
  line-height: 1.05;
  font-weight: 900;
  letter-spacing: -0.03em;
  color: var(--color-text);
  text-shadow: 0 2px 8px rgba(0,0,0,0.08);
}

.hero-desc {
  font-size: 1.1rem;
  color: var(--color-text-muted);
  line-height: 1.75;
  max-width: 560px;
}

.hero-cta {
  display: flex;
  gap: 1rem;
  flex-wrap: wrap;
}

/* Stats */
.hero-stats {
  display: flex;
  align-items: center;
  gap: 2rem;
  padding: 1.5rem 2rem;
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid rgba(42, 184, 0, 0.2);
  border-radius: var(--radius-lg);
  backdrop-filter: blur(16px);
  flex-wrap: wrap;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.2rem;
}

.stat-number {
  font-size: 1.9rem;
  font-weight: 900;
  letter-spacing: -0.03em;
  line-height: 1;
}

.stat-label {
  font-size: 0.76rem;
  color: var(--color-text-muted);
  font-weight: 500;
  white-space: nowrap;
}

.stat-divider {
  width: 1px;
  height: 40px;
  background: var(--color-border);
}

/* ===== FEATURES ===== */
.features-section {
  background: #ffffff;
  position: relative;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(290px, 1fr));
  gap: 1.5rem;
}

.feature-card {
  display: flex;
  align-items: flex-start;
  gap: 1.25rem;
  padding: 1.75rem;
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  transition: var(--transition-slow);
  box-shadow: var(--shadow-card);
}

.feature-card:hover {
  border-color: rgba(42, 184, 0, 0.3);
  box-shadow: var(--shadow-card-hover), var(--shadow-glow);
  transform: translateY(-4px);
}

/* Feature number (01, 02, ...) */
.feature-num-wrap {
  flex-shrink: 0;
  width: 56px;
  height: 56px;
  border-radius: var(--radius-md);
  background: linear-gradient(135deg, rgba(42, 184, 0, 0.1), rgba(0, 196, 154, 0.08));
  border: 1px solid rgba(42, 184, 0, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
}

.feature-num {
  font-size: 1.1rem;
  font-weight: 800;
  color: var(--color-primary);
  letter-spacing: -0.03em;
  line-height: 1;
  font-family: 'Poppins', sans-serif;
}

.feature-content h3 {
  font-size: 0.98rem;
  font-weight: 700;
  margin-bottom: 0.4rem;
}

.feature-content p {
  font-size: 0.85rem;
  color: var(--color-text-muted);
  line-height: 1.65;
}

/* ===== ABOUT ===== */
.about-section {
  background: var(--color-bg);
}

.about-inner {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 5rem;
  align-items: center;
}

.about-left {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.about-left .tag {
  display: inline-flex;
  width: fit-content;
  align-items: center;
  gap: 0.5rem;
  padding: 0.35rem 1rem;
  background: var(--color-primary-light);
  border: 1px solid rgba(52, 225, 8, 0.3);
  border-radius: var(--radius-full);
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--color-primary);
  letter-spacing: 0.06em;
}

.about-left h2 {
  font-size: clamp(1.8rem, 4vw, 2.75rem);
  font-weight: 900;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.about-left p {
  color: var(--color-text-dim);
  line-height: 1.8;
  font-size: 0.95rem;
}

.about-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin-top: 0.5rem;
}

.chip {
  padding: 0.35rem 0.9rem;
  border-radius: var(--radius-full);
  font-size: 0.8rem;
  font-weight: 600;
  background: var(--color-primary-light);
  color: var(--color-primary);
  border: 1px solid rgba(52, 225, 8, 0.25);
}

.about-right {
  display: flex;
  justify-content: center;
}

.about-img-wrap {
  position: relative;
  max-width: 440px;
  width: 100%;
}

.about-img {
  width: 100%;
  border-radius: var(--radius-xl);
  object-fit: cover;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15), 0 0 40px rgba(42, 184, 0, 0.1);
  border: 2px solid rgba(42, 184, 0, 0.15);
}

.about-img-badge {
  position: absolute;
  bottom: -1.5rem;
  left: -1.5rem;
  background: var(--color-bg-card);
  border: 1px solid rgba(42, 184, 0, 0.3);
  border-radius: var(--radius-lg);
  padding: 1rem 1.5rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  box-shadow: var(--shadow-card-hover), var(--shadow-glow);
}

.badge-number {
  font-size: 1.5rem;
  font-weight: 900;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.badge-text {
  font-size: 0.72rem;
  color: var(--color-text-muted);
  font-weight: 500;
  white-space: nowrap;
}

/* ===== CTA Section ===== */
.cta-section {
  padding: 4rem 0;
}

.cta-card {
  position: relative;
  overflow: hidden;
  background: linear-gradient(135deg, rgba(42, 184, 0, 0.06), rgba(0, 196, 154, 0.04));
  border: 1px solid rgba(42, 184, 0, 0.2);
  border-radius: var(--radius-xl);
  padding: 4rem;
  text-align: center;
}

.cta-glow {
  position: absolute;
  width: 400px;
  height: 400px;
  background: radial-gradient(circle, rgba(42, 184, 0, 0.12), transparent);
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
  border-radius: 50%;
  filter: blur(40px);
}

.cta-content {
  position: relative;
  z-index: 1;
}

.cta-content h2 {
  font-size: clamp(1.75rem, 4vw, 2.5rem);
  font-weight: 800;
  margin-bottom: 1rem;
}

.cta-content p {
  color: var(--color-text-muted);
  font-size: 1rem;
  margin-bottom: 2rem;
  max-width: 480px;
  margin-left: auto;
  margin-right: auto;
}

.cta-buttons {
  display: flex;
  gap: 1rem;
  justify-content: center;
  flex-wrap: wrap;
}

/* ===== Contact ===== */
.contact-section {
  background: #ffffff;
}

.contact-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 1.5rem;
}

.contact-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: 2rem;
  text-align: center;
  transition: var(--transition-slow);
  box-shadow: var(--shadow-card);
}

.contact-card:hover {
  border-color: rgba(42, 184, 0, 0.3);
  transform: translateY(-4px);
  box-shadow: var(--shadow-card-hover), var(--shadow-glow);
}

.contact-icon {
  width: 52px;
  height: 52px;
  margin: 0 auto 1rem;
  background: linear-gradient(135deg, rgba(42, 184, 0, 0.1), rgba(0, 196, 154, 0.08));
  border: 1px solid rgba(42, 184, 0, 0.2);
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
}

.contact-icon svg {
  width: 22px;
  height: 22px;
  color: var(--color-primary);
}

.contact-card h3 {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 0.5rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.contact-card p {
  font-size: 0.88rem;
  color: var(--color-text-muted);
  line-height: 1.6;
}

/* ===== FOOTER ===== */
.footer {
  border-top: 1px solid var(--color-border);
  padding: 2.5rem 0;
  background: #ffffff;
}

.footer-inner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 1.5rem;
}

.footer-brand {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.footer-logo {
  height: 36px;
  width: auto;
  object-fit: contain;
  filter: drop-shadow(0 0 8px rgba(52, 225, 8, 0.3));
}

.footer-brand-text {
  display: flex;
  flex-direction: column;
}

.footer-name {
  font-size: 1.05rem;
  font-weight: 800;
  line-height: 1.2;
}

.footer-tagline {
  font-size: 0.72rem;
  color: var(--color-text-muted);
  font-weight: 500;
}

.footer-links {
  display: flex;
  gap: 1.5rem;
}

.footer-link {
  font-size: 0.85rem;
  color: var(--color-text-muted);
  transition: var(--transition);
  cursor: pointer;
}

.footer-link:hover {
  color: var(--color-primary);
}

.footer-copy {
  font-size: 0.82rem;
  color: var(--color-text-muted);
}

/* ===== Section Tag ===== */
.section-header .tag {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.35rem 1rem;
  background: var(--color-primary-light);
  border: 1px solid rgba(52, 225, 8, 0.3);
  border-radius: var(--radius-full);
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--color-primary);
  letter-spacing: 0.06em;
  text-transform: uppercase;
  margin-bottom: 1rem;
}

/* ===== RESPONSIVE ===== */

/* --- Tablet (≤ 900px) --- */
@media (max-width: 900px) {
  .about-inner {
    grid-template-columns: 1fr;
    gap: 2.5rem;
  }

  .about-right {
    order: -1;
  }

  .about-img-wrap {
    max-width: 380px;
    margin: 0 auto;
  }

  .about-img-badge {
    bottom: -1rem;
    left: 50%;
    transform: translateX(-50%);
  }

  .hero-stats {
    gap: 1.25rem;
    padding: 1.25rem 1.5rem;
  }

  .stat-divider {
    height: 30px;
  }

  .features-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .contact-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

/* --- Mobile (≤ 600px) --- */
@media (max-width: 600px) {
  /* Hero */
  .hero-content {
    padding-top: 5.5rem;
    padding-bottom: 4rem;
    gap: 1.1rem;
  }

  .hero-title {
    font-size: clamp(1.9rem, 9vw, 2.6rem);
  }

  .hero-desc {
    font-size: 0.92rem;
    line-height: 1.7;
  }

  .hero-cta {
    gap: 0.75rem;
  }

  .slider-btn {
    display: none;
  }

  .hero-dots {
    bottom: 1.25rem;
    right: 1.25rem;
  }

  /* Stats - 2x2 grid on mobile */
  .hero-stats {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
    padding: 1.1rem;
    text-align: center;
  }

  .stat-divider {
    display: none;
  }

  .stat-item {
    align-items: center;
    padding: 0.5rem;
    background: rgba(42, 184, 0, 0.05);
    border-radius: var(--radius-md);
    border: 1px solid rgba(42, 184, 0, 0.1);
  }

  .stat-number {
    font-size: 1.5rem;
  }

  /* Features */
  .features-grid {
    grid-template-columns: 1fr;
    gap: 1rem;
  }

  .feature-card {
    padding: 1.25rem;
    gap: 1rem;
  }

  .feature-icon-wrap {
    width: 48px;
    height: 48px;
    flex-shrink: 0;
  }

  .feature-icon {
    font-size: 1.5rem;
  }

  /* About */
  .about-section {
    padding: 3.5rem 0 4rem;
  }

  .about-inner {
    gap: 2rem;
  }

  .about-left {
    gap: 1rem;
  }

  .about-left h2 {
    font-size: clamp(1.6rem, 7vw, 2.2rem);
  }

  .about-left p {
    font-size: 0.88rem;
  }

  .about-chips {
    gap: 0.5rem;
  }

  .chip {
    font-size: 0.75rem;
    padding: 0.28rem 0.7rem;
  }

  .about-img-badge {
    position: static;
    transform: none;
    margin: 1rem auto 0;
    width: fit-content;
  }

  /* CTA */
  .cta-section {
    padding: 2.5rem 0;
  }

  .cta-card {
    padding: 2.5rem 1.25rem;
    border-radius: var(--radius-lg);
  }

  .cta-content h2 {
    font-size: 1.6rem;
  }

  .cta-content p {
    font-size: 0.88rem;
  }

  .cta-buttons {
    flex-direction: column;
    align-items: center;
    gap: 0.75rem;
  }

  .cta-buttons .btn {
    width: 100%;
    justify-content: center;
    max-width: 320px;
  }

  /* Contact */
  .contact-grid {
    grid-template-columns: 1fr;
    gap: 1rem;
  }

  .contact-card {
    padding: 1.5rem;
    display: flex;
    align-items: center;
    text-align: left;
    gap: 1rem;
  }

  .contact-icon {
    margin-bottom: 0;
    flex-shrink: 0;
    width: 44px;
    height: 44px;
  }

  .contact-card h3 {
    font-size: 0.8rem;
    margin-bottom: 0.2rem;
  }

  .contact-card p {
    font-size: 0.83rem;
  }

  /* Footer */
  .footer {
    padding: 2rem 0;
  }

  .footer-inner {
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 1.1rem;
  }

  .footer-brand {
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
  }

  .footer-logo {
    height: 32px;
  }

  .footer-links {
    flex-wrap: wrap;
    justify-content: center;
    gap: 1rem;
  }

  .footer-copy {
    font-size: 0.78rem;
  }
}

/* --- Samsung S20 FE & similar (≤ 430px) --- */
@media (max-width: 430px) {
  /* Adjust container padding */
  .container {
    padding: 0 1rem;
  }

  /* Navbar */
  .hero-content {
    padding-top: 5rem;
    padding-bottom: 3.5rem;
    gap: 1rem;
  }

  .hero-badge {
    font-size: 0.74rem;
    padding: 0.35rem 0.9rem;
  }

  .hero-title {
    font-size: clamp(1.75rem, 8.5vw, 2.2rem);
    letter-spacing: -0.02em;
  }

  .hero-desc {
    font-size: 0.88rem;
  }

  .hero-cta {
    flex-direction: column;
    width: 100%;
  }

  .hero-cta .btn {
    width: 100%;
    justify-content: center;
  }

  .hero-stats {
    padding: 1rem;
    gap: 0.75rem;
  }

  .stat-number {
    font-size: 1.35rem;
  }

  .stat-label {
    font-size: 0.68rem;
  }

  /* Features */
  .feature-card {
    padding: 1.1rem;
  }

  .feature-content h3 {
    font-size: 0.92rem;
  }

  .feature-content p {
    font-size: 0.8rem;
  }

  /* Section headers */
  .section-header h2 {
    font-size: 1.65rem;
  }

  .section-header p {
    font-size: 0.9rem;
  }

  /* About */
  .about-left h2 {
    font-size: clamp(1.5rem, 7.5vw, 2rem);
  }

  /* CTA */
  .cta-card {
    padding: 2rem 1rem;
  }

  .cta-content h2 {
    font-size: 1.4rem;
  }

  /* Contact */
  .contact-card {
    padding: 1.1rem;
  }
}

</style>
