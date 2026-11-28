<template>
  <div class="custom-scope">
    <!-- 刊头：站点名 + 直排小字导航 -->
    <header class="custom-header">
      <div class="mx-auto flex h-16 w-full max-w-[1180px] items-center gap-3 px-4 sm:px-6">
        <RouterLink
          to="/"
          class="custom-wordmark inline-flex min-w-0 shrink-0 items-center gap-2.5 text-[20px] text-foreground"
          :title="brandSiteName"
        >
          <img
            v-if="brandLogo"
            :src="brandLogo"
            :alt="brandSiteName"
            class="h-8 max-w-[150px] object-contain"
          />
          <template v-else>
            <span class="grid h-8 w-8 shrink-0 place-items-center rounded-[2px] bg-foreground text-[15px] font-extrabold text-background">
              {{ brandInitial }}
            </span>
            <span class="truncate">{{ brandSiteName }}</span>
          </template>
        </RouterLink>

        <nav class="hidden min-w-0 items-center gap-0.5 overflow-x-auto scrollbar-hide md:flex" :aria-label="t('nav.home')">
          <template v-for="item in primaryNavItems" :key="item.key">
            <RouterLink
              v-if="item.type === 'route'"
              :to="item.path"
              class="custom-nav-link"
              :class="{ 'is-active': isActivePath(item.path) }"
            >
              {{ item.label }}
            </RouterLink>
            <a
              v-else
              :href="item.path"
              :target="item.target"
              rel="noopener noreferrer"
              class="custom-nav-link"
            >
              {{ item.label }}
            </a>
          </template>
        </nav>

        <div class="ml-auto flex shrink-0 items-center gap-1">
          <button
            type="button"
            class="grid h-9 w-9 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            :aria-label="t('resellerConsole.common.toggleTheme')"
            @click="toggleTheme"
          >
            <Sun v-if="theme === 'dark'" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </button>

          <Popover v-model:open="langOpen">
            <PopoverTrigger as-child>
              <button
                type="button"
                class="hidden h-9 items-center gap-1 rounded-full px-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground sm:inline-flex"
                :aria-label="t('navbar.selectLanguage')"
              >
                <Languages class="h-4 w-4" />
                <span>{{ currentLocaleLabel }}</span>
              </button>
            </PopoverTrigger>
            <PopoverContent align="end" class="w-40 rounded-[6px] border bg-card p-1.5 shadow-[var(--ct-shadow-float)]">
              <div class="border-b px-2.5 pb-1.5 pt-1 text-[11px] font-semibold text-muted-foreground">
                {{ t('navbar.selectLanguage') }}
              </div>
              <div class="mt-1 space-y-0.5">
                <button
                  v-for="lang in languages"
                  :key="lang.code"
                  type="button"
                  class="flex w-full items-center justify-between rounded-[2px] px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-secondary"
                  :class="appStore.locale === lang.code ? 'font-semibold text-primary' : 'text-muted-foreground'"
                  @click="changeLanguage(lang.code)"
                >
                  <span>{{ lang.name }}</span>
                  <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-primary"></span>
                </button>
              </div>
            </PopoverContent>
          </Popover>

          <RouterLink
            to="/cart"
            class="relative inline-flex h-9 items-center gap-1.5 rounded-full border border-border px-3 text-xs font-semibold text-foreground transition-colors hover:border-foreground"
            :aria-label="t('navbar.cart')"
            :title="t('navbar.cart')"
          >
            <ShoppingCart class="h-4 w-4" />
            <span
              v-if="cartCount > 0"
              class="grid h-4 min-w-4 place-items-center rounded-full bg-primary px-1 text-[10px] font-bold leading-none text-primary-foreground"
            >
              {{ cartCount > 99 ? '99+' : cartCount }}
            </span>
          </RouterLink>

          <template v-if="userAuthStore.isAuthenticated">
            <RouterLink
              to="/me"
              class="hidden h-9 items-center gap-1.5 rounded-full bg-foreground px-3.5 text-xs font-semibold text-background transition-opacity hover:opacity-90 lg:inline-flex"
            >
              <User class="h-4 w-4" />
              <span>{{ t('navbar.personalCenter') }}</span>
            </RouterLink>
            <button
              type="button"
              class="hidden h-9 w-9 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive lg:grid"
              :aria-label="t('navbar.logout')"
              :title="t('navbar.logout')"
              @click="userAuthStore.logout()"
            >
              <LogOut class="h-4 w-4" />
            </button>
          </template>
          <RouterLink
            v-else
            to="/auth/login"
            class="hidden h-9 items-center justify-center rounded-full bg-foreground px-4 text-xs font-semibold text-background transition-opacity hover:opacity-90 lg:inline-flex"
          >
            {{ t('navbar.login') }}
          </RouterLink>

          <button
            type="button"
            class="grid h-9 w-9 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground md:hidden"
            :aria-label="t('navbar.more')"
            @click="showMobileMenu = !showMobileMenu"
          >
            <Menu class="h-4 w-4" />
          </button>
        </div>
      </div>
    </header>

    <main class="flex-1">
      <slot />
    </main>

    <!-- 页脚：刊末版权栏 -->
    <footer class="border-t-2 border-foreground/85 bg-card">
      <div class="mx-auto grid w-full max-w-[1180px] grid-cols-1 gap-8 px-4 py-12 sm:grid-cols-2 sm:px-6 lg:grid-cols-[1.6fr_repeat(2,1fr)]">
        <div>
          <RouterLink class="custom-wordmark inline-flex items-center gap-2.5 text-[19px] text-foreground" to="/" :title="brandSiteName">
            <img v-if="brandLogo" :src="brandLogo" :alt="brandSiteName" class="h-8 max-w-[160px] object-contain" />
            <template v-else>
              <span class="grid h-8 w-8 shrink-0 place-items-center rounded-[2px] bg-foreground text-[15px] font-extrabold text-background">{{ brandInitial }}</span>
              <span>{{ brandSiteName }}</span>
            </template>
          </RouterLink>
          <p class="mt-3 max-w-[38ch] text-sm leading-relaxed text-muted-foreground">
            {{ brandDescription || t('footer.description') }}
          </p>
        </div>

        <div>
          <h4 class="mb-3 text-xs font-bold uppercase tracking-[0.14em] text-foreground">{{ t('footer.quickLinks') }}</h4>
          <ul class="space-y-1.5">
            <li v-for="item in quickLinks" :key="item.path">
              <RouterLink :to="item.path" class="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <component :is="item.icon" class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" />
                {{ t(item.label) }}
              </RouterLink>
            </li>
          </ul>
        </div>

        <div>
          <h4 class="mb-3 text-xs font-bold uppercase tracking-[0.14em] text-foreground">{{ t('footer.contact') }}</h4>
          <ul class="space-y-1.5">
            <li v-if="contact?.telegram">
              <a :href="contact.telegram" target="_blank" rel="noopener noreferrer" class="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <Send class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" /> Telegram
              </a>
            </li>
            <li v-if="contact?.whatsapp">
              <a :href="contact.whatsapp" target="_blank" rel="noopener noreferrer" class="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <MessageCircle class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" /> WhatsApp
              </a>
            </li>
            <li v-if="contact?.email">
              <a :href="`mailto:${contact.email}`" class="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <Mail class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" /> {{ t('footer.email') }}
              </a>
            </li>
            <li v-if="contact?.support_url">
              <a :href="contact.support_url" :target="contact.support_url.startsWith('https://') ? '_blank' : undefined" rel="noopener noreferrer" class="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <Headphones class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" /> {{ t('footer.supportUrl') }}
              </a>
            </li>
            <li v-if="!userAuthStore.isAuthenticated">
              <RouterLink to="/guest/orders" class="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <ClipboardList class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" /> {{ t('navbar.guestOrders') }}
              </RouterLink>
            </li>
          </ul>
        </div>
      </div>

      <div class="border-t">
        <div class="mx-auto flex w-full max-w-[1180px] flex-col items-center justify-between gap-3 px-4 py-5 text-xs text-muted-foreground sm:flex-row sm:px-6">
          <p>&copy; {{ currentYear }} {{ brandSiteName }}. {{ t('footer.rights') }}</p>
          <div class="flex flex-wrap items-center justify-center gap-x-4 gap-y-1">
            <RouterLink to="/privacy" class="transition-colors hover:text-foreground">{{ t('footer.privacy') }}</RouterLink>
            <RouterLink to="/terms" class="transition-colors hover:text-foreground">{{ t('footer.terms') }}</RouterLink>
            <a
              v-for="link in footerLinks"
              :key="link.name"
              :href="link.url || 'javascript:void(0)'"
              :target="link.url ? '_blank' : undefined"
              rel="noopener noreferrer"
              class="transition-colors hover:text-foreground"
            >{{ link.name }}</a>
          </div>
        </div>
      </div>
    </footer>

    <BackToTop />
    <MobileBottomNav v-if="route.name !== 'product-detail'" />

    <!-- 移动端抽屉 -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition duration-150 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="showMobileMenu"
          class="fixed inset-0 z-[60] bg-black/50 md:hidden"
          @click="showMobileMenu = false"
        ></div>
      </Transition>

      <Transition
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="translate-x-full"
        enter-to-class="translate-x-0"
        leave-active-class="transition duration-150 ease-in"
        leave-from-class="translate-x-0"
        leave-to-class="translate-x-full"
      >
        <div
          v-if="showMobileMenu"
          class="fixed bottom-0 right-0 top-0 z-[70] w-72 max-w-[82vw] overflow-y-auto border-l-2 border-foreground bg-card p-5 md:hidden"
        >
          <div class="mb-4 flex items-center justify-between border-b pb-3">
            <span class="text-xs font-bold uppercase tracking-[0.14em] text-muted-foreground">{{ t('navbar.more') }}</span>
            <button
              type="button"
              class="grid h-8 w-8 place-items-center rounded-full bg-secondary text-foreground"
              @click="showMobileMenu = false"
            >
              <X class="h-4 w-4" />
            </button>
          </div>

          <nav class="space-y-1">
            <template v-for="item in primaryNavItems" :key="`m-${item.key}`">
              <RouterLink
                v-if="item.type === 'route'"
                :to="item.path"
                class="flex items-center gap-3 rounded-[2px] px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                @click="showMobileMenu = false"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0 opacity-70" aria-hidden="true" />
                <span>{{ item.label }}</span>
              </RouterLink>
              <a
                v-else
                :href="item.path"
                :target="item.target"
                rel="noopener noreferrer"
                class="flex items-center gap-3 rounded-[2px] px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                @click="showMobileMenu = false"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0 opacity-70" aria-hidden="true" />
                <span>{{ item.label }}</span>
              </a>
            </template>

            <RouterLink
              v-if="!userAuthStore.isAuthenticated"
              to="/guest/orders"
              class="flex items-center gap-3 rounded-[2px] px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="showMobileMenu = false"
            >
              <ClipboardList class="h-4 w-4 shrink-0 opacity-70" aria-hidden="true" />
              <span>{{ t('navbar.guestOrders') }}</span>
            </RouterLink>
            <RouterLink
              v-if="userAuthStore.isAuthenticated"
              to="/me"
              class="flex items-center gap-3 rounded-[2px] px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="showMobileMenu = false"
            >
              <User class="h-4 w-4 shrink-0 opacity-70" aria-hidden="true" />
              <span>{{ t('navbar.personalCenter') }}</span>
            </RouterLink>
            <RouterLink
              v-else
              to="/auth/login"
              class="flex items-center gap-3 rounded-[2px] px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="showMobileMenu = false"
            >
              <User class="h-4 w-4 shrink-0 opacity-70" aria-hidden="true" />
              <span>{{ t('navbar.login') }}</span>
            </RouterLink>
            <button
              v-if="userAuthStore.isAuthenticated"
              type="button"
              class="flex w-full items-center gap-3 rounded-[2px] px-3 py-2.5 text-left text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="userAuthStore.logout(); showMobileMenu = false"
            >
              <LogOut class="h-4 w-4 shrink-0 opacity-70" aria-hidden="true" />
              <span>{{ t('navbar.logout') }}</span>
            </button>
          </nav>

          <div class="mt-5 border-t pt-4">
            <div class="mb-1 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted-foreground">
              {{ t('navbar.selectLanguage') }}
            </div>
            <button
              v-for="lang in languages"
              :key="`ml-${lang.code}`"
              type="button"
              class="flex w-full items-center justify-between rounded-[2px] px-3 py-2 text-left text-sm transition-colors hover:bg-secondary"
              :class="appStore.locale === lang.code ? 'font-semibold text-primary' : 'text-muted-foreground'"
              @click="changeLanguage(lang.code); showMobileMenu = false"
            >
              {{ lang.name }}
              <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-primary"></span>
            </button>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ClipboardList,
  Headphones,
  Languages,
  LogOut,
  Mail,
  Menu,
  MessageCircle,
  Moon,
  Send,
  ShoppingCart,
  Sun,
  User,
  X,
} from 'lucide-vue-next'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import BackToTop from '../../../components/BackToTop.vue'
import MobileBottomNav from '../../../components/MobileBottomNav.vue'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig } from '../../../composables/useNavConfig'
import { useFooterConfig } from '../../../composables/useFooterConfig'
import { useTheme } from '../../../utils/theme'
import '../styles/custom.css'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems } = useNavConfig()
const {
  currentYear,
  brandSiteName,
  brandInitial,
  brandLogo,
  brandDescription,
  contact,
  quickLinks,
  footerLinks,
} = useFooterConfig({ includeNotice: true })

const showMobileMenu = ref(false)
const langOpen = ref(false)

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const currentLocaleLabel = computed(() => {
  if (appStore.locale === 'en-US') return 'EN'
  return appStore.locale === 'zh-TW' ? '繁' : '简'
})

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}

const cartCount = computed(() => cartStore.totalItems)

const isActivePath = (path: string): boolean => {
  if (path === '/') return route.path === '/'
  return route.path === path || route.path.startsWith(`${path}/`)
}

onMounted(() => {
  // Teleport 到 body 的浮层（弹窗 / Toast / Select）靠 body.custom-tokens 继承纸张令牌
  document.body.classList.add('custom-tokens')
})

onUnmounted(() => {
  document.body.classList.remove('custom-tokens')
})
</script>

<style scoped>
.scrollbar-hide {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}
</style>
