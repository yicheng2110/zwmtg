<template>
  <div class="min-h-screen bg-background pb-16 pt-24 text-foreground">
    <div class="container mx-auto px-4">
      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_280px]">
        <!-- 主列：搜索 + 文章列表 -->
        <div class="min-w-0">
          <form class="theme-float flex gap-2 rounded-[16px] bg-card p-3" @submit.prevent="reload">
            <input
              v-model="searchKeyword"
              type="text"
              :placeholder="t('blog.searchPlaceholder')"
              :aria-label="t('blog.searchPlaceholder')"
              class="h-11 min-w-0 flex-1 rounded-md border border-border bg-background px-4 text-sm text-foreground outline-none transition-colors placeholder:text-muted-foreground focus:border-primary"
            />
            <button
              type="submit"
              class="h-11 shrink-0 rounded-md bg-primary px-6 text-sm font-semibold text-primary-foreground transition-opacity hover:opacity-90"
            >
              {{ t('blog.searchAction') }}
            </button>
          </form>

          <div v-if="loading" class="theme-float mt-5 rounded-[16px] bg-card px-5 md:px-7" aria-hidden="true">
            <div v-for="i in 4" :key="i" class="border-b border-border py-6 last:border-0">
              <div class="h-6 w-2/3 rounded theme-skeleton"></div>
              <div class="mt-3 h-4 w-44 rounded theme-skeleton"></div>
              <div class="mt-4 space-y-2">
                <div class="h-3.5 w-full rounded theme-skeleton"></div>
                <div class="h-3.5 w-5/6 rounded theme-skeleton"></div>
              </div>
            </div>
          </div>

          <div v-else-if="posts.length > 0" class="theme-float mt-5 rounded-[16px] bg-card px-5 md:px-7">
            <article v-for="post in posts" :key="post.id" class="border-b border-border py-6 last:border-b-0">
              <router-link
                :to="`/blog/${post.slug}`"
                class="group block focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-primary"
              >
                <h2 class="text-xl font-bold leading-snug tracking-tight transition-colors group-hover:text-primary md:text-[22px]">
                  {{ getLocalizedText(post.title) }}
                </h2>
                <div class="mt-2.5 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-muted-foreground">
                  <Badge variant="info">{{ postTypeLabel(post) }}</Badge>
                  <span>{{ t('blog.publishedAt') }}: {{ formatDateTime(post.published_at) }}</span>
                </div>
                <p v-if="getLocalizedText(post.summary)" class="mt-3 line-clamp-3 text-[15px] leading-relaxed text-muted-foreground">
                  {{ getLocalizedText(post.summary) }}
                </p>
              </router-link>
            </article>
          </div>

          <EmptyState v-else size="lg" :title="searchKeyword.trim() ? t('blog.noResults') : t('blog.empty')">
            <template #icon>
              <BookOpen class="h-16 w-16 text-muted-foreground opacity-70" :stroke-width="1.5" />
            </template>
          </EmptyState>

          <PaginationNav
            v-if="!loading && posts.length > 0"
            :current-page="currentPage"
            :total-pages="totalPages"
            :loading="loading"
            @change-page="changePage"
          />
        </div>

        <!-- 侧栏：文章分类（按文章类型筛选） -->
        <aside class="lg:sticky lg:top-24">
          <div class="theme-float rounded-[16px] bg-card p-5">
            <h2 class="text-lg font-bold tracking-tight">{{ t('blog.categories') }}</h2>
            <nav class="mt-3 space-y-1" :aria-label="t('blog.categories')">
              <button
                v-for="option in typeOptions"
                :key="option.value"
                type="button"
                class="block w-full rounded-md px-3 py-2 text-left text-[15px] transition-colors"
                :class="selectedType === option.value
                  ? 'bg-primary/10 font-medium text-primary'
                  : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
                :aria-pressed="selectedType === option.value"
                @click="selectedType = option.value"
              >
                {{ option.label }}
              </button>
            </nav>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BookOpen } from 'lucide-vue-next'
import { Badge } from '@/components/ui/badge'
import EmptyState from '../../components/EmptyState.vue'
import PaginationNav from '../../components/PaginationNav.vue'
import { usePostList } from '../../composables/usePostList'

const { t } = useI18n()

type PostTypeFilter = '' | 'blog' | 'notice'
const selectedType = ref<PostTypeFilter>('')

const {
  loading, posts, currentPage, totalPages, searchKeyword,
  getLocalizedText, changePage, reload,
} = usePostList(selectedType, { title: () => t('nav.blog'), canonicalPath: '/blog' })

const typeOptions = computed<{ value: PostTypeFilter; label: string }[]>(() => [
  { value: '', label: t('blog.allCategories') },
  { value: 'blog', label: t('nav.blog') },
  { value: 'notice', label: t('nav.notice') },
])

const postTypeLabel = (post: { type?: string }) => (post.type === 'notice' ? t('nav.notice') : t('nav.blog'))

// 截图样式：YYYY-MM-DD HH:mm:ss，本地时区
const formatDateTime = (value?: string) => {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}
</script>
