<template>
  <div class="laundry-card">
    <!-- Gambar -->
    <div class="card-img-wrapper">
      <img
        v-if="laundry.image_url && !imgError"
        :src="laundry.image_url"
        :alt="laundry.name"
        class="card-img"
        @error="imgError = true"
      />
      <div v-else class="card-img-placeholder">
        <svg class="placeholder-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
          <path d="M3 12h18M3 12l2 9h14l2-9M12 3v9M7 12l5 5 5-5"/>
          <circle cx="12" cy="3" r="1.5" fill="currentColor"/>
        </svg>
        <span class="placeholder-text">Arrow Laundry</span>
      </div>

      <!-- Status Badge -->
      <span class="status-badge" :class="laundry.is_active ? 'status-active' : 'status-closed'">
        <span class="status-dot"></span>
        {{ laundry.is_active ? 'Buka' : 'Tutup' }}
      </span>

      <!-- Hover shine -->
      <div class="card-shine"></div>
    </div>

    <!-- Info -->
    <div class="card-body">
      <div class="card-header-row">
        <h3 class="card-title">{{ laundry.name }}</h3>
        <span class="service-count-badge">{{ laundry.services?.length || 0 }} Layanan</span>
      </div>

      <p class="card-address">
        <svg class="pin-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/>
          <circle cx="12" cy="10" r="3"/>
        </svg>
        {{ laundry.address || 'Alamat tidak tersedia' }}
      </p>

      <!-- Layanan -->
      <div class="services-section" v-if="laundry.services && laundry.services.length">
        <button class="services-header" @click="expanded = !expanded">
          <span class="services-label">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
              <path d="M9 11l3 3L22 4"/>
              <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>
            </svg>
            Lihat Layanan
          </span>
          <svg class="chevron-icon" :class="{ rotated: expanded }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M6 9l6 6 6-6"/>
          </svg>
        </button>

        <Transition name="slide">
          <ul v-if="expanded" class="services-list">
            <li v-for="svc in laundry.services" :key="svc.id" class="service-item">
              <span class="service-name">{{ svc.service_name }}</span>
              <span class="service-price">
                Rp {{ svc.price.toLocaleString('id-ID') }}
                <span class="service-unit">/{{ svc.unit }}</span>
              </span>
            </li>
          </ul>
        </Transition>
      </div>

      <div v-else class="no-services">
        <span>Belum ada layanan tersedia</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

defineProps({
  laundry: { type: Object, required: true }
})

const expanded = ref(false)
const imgError = ref(false)
</script>

<style scoped>
.laundry-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  transition: var(--transition-slow);
  box-shadow: var(--shadow-card);
}

.laundry-card:hover {
  border-color: rgba(52, 225, 8, 0.3);
  box-shadow: var(--shadow-card), var(--shadow-glow);
  transform: translateY(-5px);
}

/* Image */
.card-img-wrapper {
  position: relative;
  height: 200px;
  overflow: hidden;
  background: var(--color-bg-input);
}

.card-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.5s ease;
}

.laundry-card:hover .card-img {
  transform: scale(1.08);
}

.card-img-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.6rem;
  background: linear-gradient(135deg, rgba(42, 184, 0, 0.05), rgba(0, 196, 154, 0.04));
}

.placeholder-svg {
  width: 44px;
  height: 44px;
  color: var(--color-primary);
  opacity: 0.6;
}

.placeholder-text {
  font-size: 0.8rem;
  color: var(--color-text-muted);
  font-weight: 500;
}

/* Status Badge */
.status-badge {
  position: absolute;
  top: 1rem;
  right: 1rem;
  display: flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.3rem 0.75rem;
  border-radius: var(--radius-full);
  font-size: 0.75rem;
  font-weight: 600;
  backdrop-filter: blur(8px);
}

.status-active {
  background: rgba(42, 184, 0, 0.15);
  color: var(--color-primary-dark);
  border: 1px solid rgba(42, 184, 0, 0.35);
}

.status-closed {
  background: rgba(229, 62, 62, 0.1);
  color: var(--color-danger);
  border: 1px solid rgba(229, 62, 62, 0.3);
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.status-active .status-dot {
  animation: pulse-glow 2s ease-in-out infinite;
}

/* Hover Shine Effect */
.card-shine {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    135deg,
    rgba(255,255,255,0) 40%,
    rgba(52, 225, 8, 0.06) 50%,
    rgba(255,255,255,0) 60%
  );
  opacity: 0;
  transition: opacity 0.4s ease;
}

.laundry-card:hover .card-shine {
  opacity: 1;
}

/* Body */
.card-body {
  padding: 1.35rem;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
}

.card-header-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 0.75rem;
}

.card-title {
  font-size: 1.05rem;
  font-weight: 700;
  color: var(--color-text);
  line-height: 1.3;
}

.service-count-badge {
  flex-shrink: 0;
  padding: 0.2rem 0.6rem;
  background: var(--color-primary-light);
  color: var(--color-primary-dark);
  border: 1px solid rgba(42, 184, 0, 0.25);
  border-radius: var(--radius-full);
  font-size: 0.72rem;
  font-weight: 600;
  white-space: nowrap;
}

.card-address {
  font-size: 0.83rem;
  color: var(--color-text-muted);
  display: flex;
  gap: 0.4rem;
  align-items: flex-start;
  line-height: 1.5;
}

.pin-icon {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
  margin-top: 2px;
  color: var(--color-primary);
}

/* Services */
.services-section {
  margin-top: 0.5rem;
  border-top: 1px solid var(--color-border);
  padding-top: 0.75rem;
}

.services-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
  user-select: none;
  background: none;
  border: none;
  width: 100%;
  padding: 0;
  color: inherit;
  font-family: inherit;
}

.services-label {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--color-primary-dark);
}

.chevron-icon {
  width: 16px;
  height: 16px;
  color: var(--color-text-muted);
  transition: transform 0.3s ease;
}

.chevron-icon.rotated {
  transform: rotate(180deg);
}

.services-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  margin-top: 0.75rem;
}

.service-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 0.84rem;
  padding: 0.45rem 0.75rem;
  background: rgba(42, 184, 0, 0.04);
  border-radius: var(--radius-sm);
  border: 1px solid rgba(42, 184, 0, 0.1);
}

.service-name {
  color: var(--color-text-dim);
}

.service-price {
  font-weight: 700;
  color: var(--color-primary-dark);
}

.service-unit {
  font-weight: 400;
  color: var(--color-text-muted);
  font-size: 0.76rem;
}

.no-services {
  font-size: 0.82rem;
  color: var(--color-text-muted);
  font-style: italic;
  margin-top: 0.5rem;
  text-align: center;
  padding: 0.75rem;
  background: var(--color-bg-input);
  border-radius: var(--radius-sm);
}

/* Slide animation */
.slide-enter-active, .slide-leave-active {
  transition: all 0.3s ease;
  overflow: hidden;
}
.slide-enter-from, .slide-leave-to {
  opacity: 0;
  max-height: 0;
  transform: translateY(-8px);
}
.slide-enter-to, .slide-leave-from {
  opacity: 1;
  max-height: 500px;
  transform: translateY(0);
}

/* Pulse animation for active dot */
@keyframes pulse-glow {
  0%, 100% { box-shadow: 0 0 0 0 rgba(42, 184, 0, 0.4); }
  50% { box-shadow: 0 0 0 4px rgba(42, 184, 0, 0); }
}

/* ===== RESPONSIVE ===== */
@media (max-width: 600px) {
  .card-img-wrapper {
    height: 170px;
  }

  .card-body {
    padding: 1.1rem;
  }

  .card-title {
    font-size: 1rem;
  }

  /* Slightly larger touch targets */
  .services-header {
    padding: 0.5rem 0;
    min-height: 44px;
    align-items: center;
  }

  .service-item {
    padding: 0.6rem 0.75rem;
    min-height: 44px;
  }
}

/* Samsung S20 FE (≤ 430px) */
@media (max-width: 430px) {
  .card-img-wrapper {
    height: 155px;
  }

  .card-body {
    padding: 1rem;
    gap: 0.5rem;
  }

  .card-title {
    font-size: 0.95rem;
  }

  .card-address {
    font-size: 0.8rem;
  }

  .service-item {
    font-size: 0.8rem;
  }

  .service-price {
    font-size: 0.82rem;
  }
}
</style>
