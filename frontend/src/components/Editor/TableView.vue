<script setup lang="ts">
import { ref, computed } from 'vue'
import { usePageStore } from '../../stores/page'
import { Plus, Trash2, ChevronDown, MoreHorizontal, FileText, Type, Hash, CheckSquare, Calendar } from 'lucide-vue-next'
import type { models } from '../../../wailsjs/go/models'

const pageStore = usePageStore()
const isAddingProperty = ref(false)
const newPropName = ref('')
const newPropType = ref('text')

const propertyTypes = [
  { id: 'text', label: 'Text', icon: Type },
  { id: 'number', label: 'Number', icon: Hash },
  { id: 'checkbox', label: 'Checkbox', icon: CheckSquare },
  { id: 'date', label: 'Date', icon: Calendar },
]

const entries = computed(() => pageStore.currentDatabaseEntries)
const properties = computed(() => pageStore.currentProperties)

const handleAddRow = async () => {
  if (pageStore.currentPage) {
    await pageStore.createNewPage('Untitled', pageStore.currentPage.id)
  }
}

const handleAddProperty = async () => {
  console.log('handleAddProperty called', { name: newPropName.value, type: newPropType.value })
  if (newPropName.value) {
    await pageStore.addProperty(newPropName.value, newPropType.value)
    console.log('Property added, currentProperties:', pageStore.currentProperties)
    newPropName.value = ''
    isAddingProperty.value = false
  }
}

const getPropValue = (entry: any, propId: string) => {
  const pv = entry.propertyValues?.find((v: any) => v.propertyId === propId)
  return pv ? pv.value : ''
}

const updateValue = async (entryPageId: string, propId: string, value: string) => {
  await pageStore.updatePropValue(entryPageId, propId, value)
}

const deleteProperty = async (id: string) => {
  if (confirm('Delete this property and all its values?')) {
    await pageStore.removeProperty(id)
  }
}
</script>

<template>
  <div class="table-view">
    <div class="table-container">
      <table class="notion-table">
        <thead>
          <tr>
            <th class="cell-name header-cell">
              <div class="header-inner">
                <FileText :size="14" class="mr-2 opacity-50" />
                <span>Name</span>
              </div>
            </th>
            <th v-for="prop in properties" :key="prop.id" class="header-cell group">
              <div class="header-inner justify-between">
                <div class="flex items-center">
                  <component :is="propertyTypes.find(t => t.id === prop.type)?.icon || Type" :size="14" class="mr-2 opacity-50" />
                  <span>{{ prop.name }}</span>
                </div>
                <button class="opacity-0 group-hover:opacity-100 hover:text-red-500 transition-opacity" @click="deleteProperty(prop.id)">
                  <Trash2 :size="12" />
                </button>
              </div>
            </th>
            <th class="header-cell add-col-cell">
              <button v-if="!isAddingProperty" class="add-prop-btn" @click="isAddingProperty = true">
                <Plus :size="14" />
              </button>
              <div v-else class="add-prop-menu animate-scale-in">
                <input v-model="newPropName" placeholder="Property name" class="prop-input" @keyup.enter="handleAddProperty" />
                <select v-model="newPropType" class="prop-select">
                  <option v-for="t in propertyTypes" :key="t.id" :value="t.id">{{ t.label }}</option>
                </select>
                <div class="flex gap-2">
                  <button @click="handleAddProperty" class="save-btn">Add</button>
                  <button @click="isAddingProperty = false" class="cancel-btn">Cancel</button>
                </div>
              </div>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.id" class="entry-row group">
            <td class="cell-name body-cell" @click="pageStore.selectPage(entry.id)">
              <div class="cell-inner">
                <span v-if="entry.icon" class="mr-2">{{ entry.icon }}</span>
                <span class="entry-title">{{ entry.title || 'Untitled' }}</span>
                <span class="open-row opacity-0 group-hover:opacity-100 transition-opacity">Open</span>
              </div>
            </td>
            <td v-for="prop in properties" :key="prop.id" class="body-cell">
              <div class="cell-inner">
                <input 
                  v-if="prop.type === 'text' || prop.type === 'number'"
                  :type="prop.type === 'number' ? 'number' : 'text'"
                  :value="getPropValue(entry, prop.id)"
                  @blur="e => updateValue(entry.id, prop.id, (e.target as HTMLInputElement).value)"
                  class="cell-input"
                />
                <input 
                  v-else-if="prop.type === 'checkbox'"
                  type="checkbox"
                  :checked="getPropValue(entry, prop.id) === 'true'"
                  @change="e => updateValue(entry.id, prop.id, (e.target as HTMLInputElement).checked.toString())"
                  class="cell-checkbox"
                />
                <input 
                  v-else-if="prop.type === 'date'"
                  type="date"
                  :value="getPropValue(entry, prop.id)"
                  @change="e => updateValue(entry.id, prop.id, (e.target as HTMLInputElement).value)"
                  class="cell-input"
                />
              </div>
            </td>
            <td class="body-cell empty-end"></td>
          </tr>
        </tbody>
      </table>

      <!-- Bottom Actions -->
      <div class="table-actions">
        <button class="new-row-btn" @click="handleAddRow">
          <Plus :size="14" class="mr-2" />
          <span>New row</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.table-view {
  flex: 1;
  overflow: auto;
  padding: 20px 0;
}

.table-container {
  min-width: 100%;
}

.notion-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  border-top: 1px solid var(--border-color);
  border-bottom: 1px solid var(--border-color);
}

.header-cell {
  height: 34px;
  padding: 0 12px;
  text-align: left;
  font-size: 14px;
  font-weight: 400;
  color: var(--text-tertiary);
  border-right: 1px solid var(--border-color);
  border-bottom: 1px solid var(--border-color);
}

.header-inner {
  display: flex;
  align-items: center;
  white-space: nowrap;
}

.cell-name {
  width: 260px;
  position: sticky;
  left: 0;
  background: var(--bg-primary);
  z-index: 10;
}

.body-cell {
  height: 34px;
  padding: 0;
  border-right: 1px solid var(--border-color);
  border-bottom: 1px solid var(--border-color);
}

.cell-inner {
  height: 100%;
  display: flex;
  align-items: center;
  padding: 0 12px;
}

.entry-row:hover {
  background: var(--bg-secondary);
}

.entry-row:hover .cell-name {
  background: var(--bg-secondary);
}

.entry-title {
  color: var(--text-primary);
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  flex: 1;
}

.open-row {
  font-size: 11px;
  color: var(--accent-color);
  font-weight: 600;
  text-transform: uppercase;
  margin-left: 8px;
  padding: 2px 4px;
  background: rgba(99, 102, 241, 0.1);
  border-radius: 4px;
}

.cell-input {
  width: 100%;
  height: 100%;
  padding: 0;
  font-size: 14px;
  color: var(--text-primary);
  border: none;
  background: transparent;
}

.cell-checkbox {
  width: 16px;
  height: 16px;
  accent-color: var(--accent-color);
  cursor: pointer;
}

.add-col-cell {
  width: 48px;
  border-right: none;
  position: relative;
}

.add-prop-btn {
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-tertiary);
  border-radius: 4px;
}

.add-prop-btn:hover {
  background: var(--bg-tertiary);
}

.add-prop-menu {
  position: absolute;
  top: 100%;
  right: 0;
  width: 220px;
  padding: 12px;
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  box-shadow: var(--shadow-lg);
  z-index: 100;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.prop-input {
  width: 100%;
  padding: 6px 10px;
  font-size: 13px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 4px;
}

.prop-select {
  width: 100%;
  padding: 6px;
  font-size: 13px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 4px;
  color: var(--text-primary);
}

.save-btn {
  flex: 1;
  padding: 6px;
  background: var(--accent-color);
  color: white;
  font-size: 12px;
  font-weight: 600;
  border-radius: 4px;
}

.cancel-btn {
  padding: 6px 12px;
  background: var(--bg-tertiary);
  color: var(--text-secondary);
  font-size: 12px;
  border-radius: 4px;
}

.table-actions {
  padding: 8px 12px;
}

.new-row-btn {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  font-size: 14px;
  color: var(--text-tertiary);
  border-radius: 6px;
  transition: all 0.15s ease;
}

.new-row-btn:hover {
  background: var(--bg-secondary);
  color: var(--text-primary);
}

.empty-end {
  width: auto;
  border-right: none;
}
</style>
