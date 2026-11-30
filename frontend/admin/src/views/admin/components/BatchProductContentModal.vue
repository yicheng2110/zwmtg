<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import RichEditor from '@/components/RichEditor.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import type { LocalizedText } from '@/api/types'

const props = defineProps<{ modelValue: boolean; submitting: boolean }>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  save: [content: LocalizedText]
}>()

const { t } = useI18n()
const currentLang = ref('zh-CN')
const content = reactive<LocalizedText>({ 'zh-CN': '', 'zh-TW': '', 'en-US': '' })
const languages = computed(() => [
  { code: 'zh-CN', label: t('admin.common.lang.zhCN') },
  { code: 'zh-TW', label: t('admin.common.lang.zhTW') },
  { code: 'en-US', label: t('admin.common.lang.enUS') },
])

watch(() => props.modelValue, (open) => {
  if (!open) return
  currentLang.value = 'zh-CN'
  content['zh-CN'] = ''
  content['zh-TW'] = ''
  content['en-US'] = ''
})

const save = () => emit('save', { ...content })
</script>

<template>
  <Dialog :open="modelValue" @update:open="emit('update:modelValue', $event)">
    <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-5xl p-4 sm:p-6">
      <DialogHeader>
        <DialogTitle>{{ t('admin.products.batch.editContent') }}</DialogTitle>
      </DialogHeader>
      <div class="flex flex-wrap gap-2 border-b border-border">
        <Button
          v-for="language in languages"
          :key="language.code"
          type="button"
          size="sm"
          :variant="currentLang === language.code ? 'default' : 'ghost'"
          @click="currentLang = language.code"
        >{{ language.label }}</Button>
      </div>
      <RichEditor
        :model-value="content[currentLang] || ''"
        :placeholder="t('admin.products.form.contentPlaceholder')"
        @update:model-value="(value: string) => content[currentLang] = value"
      />
      <DialogFooter>
        <Button variant="outline" :disabled="submitting" @click="emit('update:modelValue', false)">{{ t('admin.common.cancel') }}</Button>
        <Button :disabled="submitting" @click="save">{{ submitting ? t('admin.common.submitting') : t('admin.common.save') }}</Button>
      </DialogFooter>
    </DialogScrollContent>
  </Dialog>
</template>
