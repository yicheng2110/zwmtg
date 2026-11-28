<template>
  <div class="pb-16">
    <!-- 刊首：站点题头 + 主图（真实 Banner，无配置时用站点简介） -->
    <section class="mx-auto w-full max-w-[1180px] px-4 pt-8 sm:px-6">
      <div class="flex flex-wrap items-end justify-between gap-3 border-b-2 border-foreground pb-4">
        <div class="min-w-0">
          <p class="text-[11px] font-bold uppercase tracking-[0.2em] text-primary">{{ brandSiteName }}</p>
          <h1 class="custom-display mt-2 text-[30px] font-extrabold text-foreground sm:text-[40px]">
            {{ heroTitle }}
          </h1>
        </div>
        <p class="max-w-[42ch] text-sm leading-relaxed text-muted-foreground">
          {{ brandDescription || t('footer.description') }}
        </p>
      </div>

      <div v-if="bannerLoading" class="mt-5 h-56 w-full rounded-[12px] theme-skeleton sm:h-72"></div>
      <div
        v-else-if="showHeroSection"
        class="relative isolate mt-5 flex min-h-[224px] flex-col justify-end overflow-hidden rounded-[12px] border border-border bg-neutral-900 p-6 sm:min-h-[288px] sm:p-9"
        @touchstart="onBannerTouchStart"
        @touchend="onBannerTouchEnd"
      >
        <Transition name="custom-banner-fade" mode="out-in">
          <img
            v-if="heroImage"
            :key="heroImage"
            :src="heroImage"
            alt=""
            class="absolute inset-0 -z-10 h-full w-full object-cover"
          />
        </Transition>
        <div class="absolute inset-0 -z-10 bg-gradient-to-t from-black/70 via-black/25 to-transparent"></div>

        <h2 class="custom-display line-clamp-2 max-w-[18em] text-2xl font-extrabold text-white sm:text-[34px]">
          {{ heroTitle }}
        </h2>
        <p class="mt-2 hidden max-w-xl truncate text-sm text-white/80 sm:block">{{ heroSubtitle }}</p>
        <button
          type="button"
          class="mt-4 inline-flex h-10 w-fit items-center gap-1.5 rounded-full bg-white px-5 text-sm font-semibold text-neutral-900 transition-colors hover:bg-neutral-200"
          @click="goToHeroLink"
        >
          {{ heroPrimaryButtonText }}
          <ArrowRight class="h-4 w-4" aria-hidden="true" />
        </button>

        <div v-if="bannerCount > 1" class="absolute bottom-4 right-6 flex items-center gap-1.5">
          <button
            v-for="(_, index) in banners"
            :key="`custom-dot-${index}`"
            type="button"
            class="group/dot py-2"
            :aria-label="t('common.switchBanner', { n: index + 1 })"
            :aria-current="index === currentBannerIndex"
            @click="selectHeroBanner(index)"
          >
            <span
              class="block h-1.5 rounded-full transition-all"
              :class="index === currentBannerIndex ? 'w-8 bg-white/40' : 'w-1.5 bg-white/50 group-hover/dot:bg-white/80'"
            >
              <span v-if="index === currentBannerIndex" :key="currentBannerIndex" class="custom-progress block h-full rounded-full bg-white"></span>
            </span>
          </button>
        </div>
      </div>
    </section>

    <ProductCatalog
      class="mt-8 pb-14"
      :layout="isListMode ? 'list' : 'grid'"
      @category-name="seoCategoryName = $event"
    />

    <AnnouncementModal
      v-if="activeAnnouncement"
      :announcement="activeAnnouncement"
      :visible="announcementVisible"
      @update:visible="announcementVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowRight } from 'lucide-vue-next'
import ProductCatalog from '../../components/ProductCatalog.vue'
import AnnouncementModal from '../../components/AnnouncementModal.vue'
import { usePageSeo } from '../../composables/usePageSeo'
import { useAppStore } from '../../stores/app'
import { useFooterConfig } from '../../composables/useFooterConfig'
import { useBannerCarousel } from '../../composables/useBannerCarousel'
import { useAnnouncement, type HomeAnnouncement } from '../../composables/useAnnouncement'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const { brandSiteName, brandDescription } = useFooterConfig()

const isListMode = computed(() => appStore.config?.template_mode === 'list')

const {
  banners,
  bannerLoading,
  currentBannerIndex,
  bannerCount,
  showHeroSection,
  heroImage,
  heroTitle,
  heroSubtitle,
  heroPrimaryButtonText,
  loadBanners,
  selectHeroBanner,
  goToHeroLink,
  onBannerTouchStart,
  onBannerTouchEnd,
  stopHeroAutoPlay,
} = useBannerCarousel()

const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)

const seoCategoryName = ref('')
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') {
      return seoCategoryName.value || t('nav.products')
    }
    if (route.name === 'products') return t('nav.products')
    return undefined
  },
})

const showAnnouncementIfNeeded = () => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && shouldShow(announcement)) {
    activeAnnouncement.value = announcement
    announcementVisible.value = true
  }
}

onMounted(async () => {
  await appStore.loadConfig()
  await loadBanners()
  showAnnouncementIfNeeded()
})

onUnmounted(() => {
  stopHeroAutoPlay()
})
</script>

<style scoped>
.custom-banner-fade-enter-active,
.custom-banner-fade-leave-active {
  transition: opacity 300ms ease;
}
.custom-banner-fade-enter-from,
.custom-banner-fade-leave-to {
  opacity: 0;
}

/* 时长需与 useBannerCarousel 的自动轮播间隔（5s）一致 */
.custom-progress {
  transform-origin: left;
  animation: custom-progress 5s linear both;
}
@keyframes custom-progress {
  from { transform: scaleX(0); }
}
@media (prefers-reduced-motion: reduce) {
  .custom-progress { animation: none; }
}
</style>
