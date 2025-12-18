<script setup lang="ts">
import { ref, computed } from 'vue'
import { usePageStore } from '../../stores/page'
import { X, Copy, Download, Check, FileText } from 'lucide-vue-next'
import { ExportToMarkdown } from '../../../wailsjs/go/main/App'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits(['close'])

const pageStore = usePageStore()
const exportContent = ref('')
const loading = ref(false)
const copied = ref(false)

const currentPageTitle = computed(() => pageStore.currentPage?.title || 'Untitled')

const loadExport = async () => {
  if (!pageStore.currentPage) return
  loading.value = true
  try {
    exportContent.value = await ExportToMarkdown(pageStore.currentPage.id)
  } catch (e) {
    console.error(e)
    exportContent.value = 'Export failed'
  }
  loading.value = false
}

// Load content when modal opens
const onShow = () => {
  if (props.show) {
    loadExport()
    copied.value = false
  }
}

// Watch for show changes
import { watch } from 'vue'
watch(() => props.show, onShow)

const copyToClipboard = async () => {
  try {
    await navigator.clipboard.writeText(exportContent.value)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch (e) {
    console.error(e)
  }
}

const downloadFile = () => {
  const blob = new Blob([exportContent.value], { type: 'text/markdown' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${currentPageTitle.value}.md`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="show" class="modal-overlay" @click.self="emit('close')">
        <div class="share-modal">
          <div class="modal-header">
            <h2>Export & Share</h2>
            <button class="close-btn" @click="emit('close')">
              <X :size="18" />
            </button>
          </div>

          <div class="modal-content">
            <div class="export-info">
              <FileText :size="20" />
              <span>{{ currentPageTitle }}.md</span>
            </div>

            <div class="preview-area">
              <div v-if="loading" class="loading-text">Generating export...</div>
              <pre v-else class="markdown-preview">{{ exportContent }}</pre>
            </div>

            <div class="action-buttons">
              <button class="action-btn" @click="copyToClipboard" :class="{ success: copied }">
                <component :is="copied ? Check : Copy" :size="16" />
                <span>{{ copied ? 'Copied!' : 'Copy to Clipboard' }}</span>
              </button>
              <button class="action-btn primary" @click="downloadFile">
                <Download :size="16" />
                <span>Download .md</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.4);
  backdrop-filter: blur(4px);
}

.share-modal {
  width: 100%;
  max-width: 600px;
  max-height: 80vh;
  background: var(--bg-primary);
  border-radius: 12px;
  box-shadow: 0 16px 70px rgba(0, 0, 0, 0.2);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-color);
}

.modal-header h2 {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.close-btn {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-tertiary);
  border-radius: 6px;
}

.close-btn:hover {
  background: var(--bg-tertiary);
}

.modal-content {
  padding: 20px;
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.export-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  background: var(--bg-secondary);
  border-radius: 8px;
  margin-bottom: 16px;
  color: var(--text-secondary);
}

.export-info span {
  font-size: 14px;
  font-weight: 500;
}

.preview-area {
  flex: 1;
  min-height: 200px;
  max-height: 300px;
  overflow-y: auto;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  margin-bottom: 16px;
}

.loading-text {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-tertiary);
}

.markdown-preview {
  padding: 16px;
  font-size: 13px;
  font-family: var(--font-mono);
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--text-primary);
  margin: 0;
}

.action-buttons {
  display: flex;
  gap: 12px;
}

.action-btn {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  background: var(--bg-secondary);
  color: var(--text-primary);
  border: 1px solid var(--border-color);
  transition: all 0.15s ease;
}

.action-btn:hover {
  background: var(--bg-tertiary);
}

.action-btn.success {
  background: rgba(16, 185, 129, 0.1);
  border-color: var(--success-color);
  color: var(--success-color);
}

.action-btn.primary {
  background: var(--accent-color);
  color: white;
  border-color: transparent;
}

.action-btn.primary:hover {
  opacity: 0.9;
}

/* Transitions */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.15s ease;
}

.modal-enter-active .share-modal,
.modal-leave-active .share-modal {
  transition: transform 0.15s ease, opacity 0.15s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-from .share-modal,
.modal-leave-to .share-modal {
  opacity: 0;
  transform: scale(0.95);
}
</style>
