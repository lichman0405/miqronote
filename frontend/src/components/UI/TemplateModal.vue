<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { usePageStore } from '../../stores/page'
import { FileText, Layout, Plus, Trash2, X, BookTemplate } from 'lucide-vue-next'
import { GetTemplates, SaveAsTemplate, CreateFromTemplate, DeleteTemplate } from '../../../wailsjs/go/main/App'

const props = defineProps<{
  show: boolean
  mode: 'select' | 'save'
}>()

const emit = defineEmits(['close', 'created'])

const pageStore = usePageStore()
const templates = ref<any[]>([])
const loading = ref(false)
const templateName = ref('')
const templateDesc = ref('')

onMounted(async () => {
  await loadTemplates()
})

const loadTemplates = async () => {
  loading.value = true
  try {
    templates.value = await GetTemplates()
  } catch (e) {
    console.error(e)
  }
  loading.value = false
}

const handleSaveAsTemplate = async () => {
  if (!pageStore.currentPage || !templateName.value) return
  try {
    await SaveAsTemplate(pageStore.currentPage.id, templateName.value, templateDesc.value)
    templateName.value = ''
    templateDesc.value = ''
    await loadTemplates()
    emit('close')
  } catch (e) {
    console.error(e)
  }
}

const handleCreateFromTemplate = async (templateId: string) => {
  try {
    const newPage = await CreateFromTemplate(templateId, 'Untitled')
    await pageStore.fetchPages()
    pageStore.selectPage(newPage.id)
    emit('created', newPage)
    emit('close')
  } catch (e) {
    console.error(e)
  }
}

const handleDeleteTemplate = async (id: string, e: Event) => {
  e.stopPropagation()
  if (confirm('Delete this template?')) {
    await DeleteTemplate(id)
    await loadTemplates()
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="show" class="modal-overlay" @click.self="emit('close')">
        <div class="template-modal">
          <div class="modal-header">
            <h2>{{ mode === 'save' ? 'Save as Template' : 'Use Template' }}</h2>
            <button class="close-btn" @click="emit('close')">
              <X :size="18" />
            </button>
          </div>

          <!-- Save Mode -->
          <div v-if="mode === 'save'" class="modal-content save-mode">
            <div class="form-group">
              <label>Template Name</label>
              <input v-model="templateName" placeholder="e.g., Meeting Notes" class="form-input" />
            </div>
            <div class="form-group">
              <label>Description (optional)</label>
              <input v-model="templateDesc" placeholder="A brief description..." class="form-input" />
            </div>
            <button class="save-btn" @click="handleSaveAsTemplate" :disabled="!templateName">
              <BookTemplate :size="16" />
              <span>Save Template</span>
            </button>
          </div>

          <!-- Select Mode -->
          <div v-else class="modal-content select-mode">
            <div v-if="loading" class="loading-text">Loading templates...</div>
            <div v-else-if="!templates.length" class="empty-text">
              <p>No templates yet.</p>
              <p class="hint">Save a page as template to get started.</p>
            </div>
            <div v-else class="template-grid">
              <div 
                v-for="t in templates" 
                :key="t.id" 
                class="template-card"
                @click="handleCreateFromTemplate(t.id)"
              >
                <div class="template-icon">
                  <span v-if="t.icon">{{ t.icon }}</span>
                  <component :is="t.type === 'database' ? Layout : FileText" v-else :size="24" />
                </div>
                <div class="template-info">
                  <h4>{{ t.name }}</h4>
                  <p v-if="t.description">{{ t.description }}</p>
                </div>
                <button class="delete-btn" @click="handleDeleteTemplate(t.id, $event)">
                  <Trash2 :size="14" />
                </button>
              </div>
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

.template-modal {
  width: 100%;
  max-width: 500px;
  background: var(--bg-primary);
  border-radius: 12px;
  box-shadow: 0 16px 70px rgba(0, 0, 0, 0.2);
  overflow: hidden;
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
}

.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 6px;
}

.form-input {
  width: 100%;
  padding: 10px 12px;
  font-size: 14px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  color: var(--text-primary);
}

.form-input:focus {
  border-color: var(--accent-color);
  outline: none;
}

.save-btn {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px;
  background: var(--accent-color);
  color: white;
  border-radius: 6px;
  font-weight: 600;
  margin-top: 8px;
}

.save-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.loading-text,
.empty-text {
  text-align: center;
  color: var(--text-tertiary);
  padding: 32px;
}

.empty-text .hint {
  font-size: 13px;
  margin-top: 8px;
}

.template-grid {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.template-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.template-card:hover {
  border-color: var(--accent-color);
}

.template-icon {
  width: 44px;
  height: 44px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  background: var(--bg-primary);
  border-radius: 6px;
  color: var(--text-secondary);
}

.template-info {
  flex: 1;
  min-width: 0;
}

.template-info h4 {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
}

.template-info p {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.delete-btn {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-tertiary);
  border-radius: 4px;
  opacity: 0;
  transition: all 0.15s ease;
}

.template-card:hover .delete-btn {
  opacity: 1;
}

.delete-btn:hover {
  background: rgba(239, 68, 68, 0.1);
  color: var(--danger-color);
}

/* Transitions */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.15s ease;
}

.modal-enter-active .template-modal,
.modal-leave-active .template-modal {
  transition: transform 0.15s ease, opacity 0.15s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-from .template-modal,
.modal-leave-to .template-modal {
  opacity: 0;
  transform: scale(0.95);
}
</style>
