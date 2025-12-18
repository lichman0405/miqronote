<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { usePageStore } from '../../stores/page'
import { Plus, MoreHorizontal, GripVertical, FileText } from 'lucide-vue-next'
import draggable from 'vuedraggable'

const pageStore = usePageStore()

// Find the first 'select' type property to use for grouping
const groupByProperty = computed(() => {
  return pageStore.currentProperties.find(p => p.type === 'select')
})

// Default columns if no select property exists
const defaultColumns = ['To Do', 'In Progress', 'Done']

// Get options from the groupBy property, or use defaults
const columns = computed(() => {
  if (groupByProperty.value?.options) {
    try {
      const parsed = JSON.parse(groupByProperty.value.options)
      return Array.isArray(parsed) && parsed.length > 0 ? parsed : defaultColumns
    } catch {
      return defaultColumns
    }
  }
  return defaultColumns
})

// Group entries by their property value
const groupedEntries = computed(() => {
  const groups: Record<string, any[]> = {}
  columns.value.forEach(col => {
    groups[col] = []
  })
  // Add "No Status" column
  groups['_none'] = []

  pageStore.currentDatabaseEntries.forEach(entry => {
    const propValue = (entry as any).propertyValues?.find(
      (v: any) => v.propertyId === groupByProperty.value?.id
    )
    const status = propValue?.value || '_none'
    if (groups[status]) {
      groups[status].push(entry)
    } else {
      groups['_none'].push(entry)
    }
  })
  return groups
})

const handleAddCard = async (column: string) => {
  if (!pageStore.currentPage) return
  const newEntry = await pageStore.createNewPage('Untitled', pageStore.currentPage.id)
  if (newEntry && groupByProperty.value) {
    await pageStore.updatePropValue(newEntry.id, groupByProperty.value.id, column)
  }
}

const onDragEnd = async (column: string, evt: any) => {
  // When a card is dropped, update its status property
  if (evt.added && groupByProperty.value) {
    const entry = evt.added.element
    await pageStore.updatePropValue(entry.id, groupByProperty.value.id, column)
  }
}

const addColumn = async () => {
  if (!groupByProperty.value) {
    // Create a new select property
    await pageStore.addProperty('Status', 'select')
    // Set default options
    const prop = pageStore.currentProperties.find(p => p.type === 'select')
    if (prop) {
      prop.options = JSON.stringify(defaultColumns)
      // TODO: Update property on backend
    }
  } else {
    const newColumnName = prompt('Enter column name:')
    if (newColumnName) {
      const currentOptions = columns.value
      currentOptions.push(newColumnName)
      groupByProperty.value.options = JSON.stringify(currentOptions)
      // TODO: Persist to backend
    }
  }
}
</script>

<template>
  <div class="kanban-view">
    <div v-if="!groupByProperty" class="kanban-setup">
      <div class="setup-message">
        <h3>Set up Kanban View</h3>
        <p>Add a "Select" type property to enable the Kanban board.</p>
        <button class="setup-btn" @click="addColumn">
          <Plus :size="16" />
          <span>Add Status Property</span>
        </button>
      </div>
    </div>

    <div v-else class="kanban-board">
      <div 
        v-for="column in columns" 
        :key="column" 
        class="kanban-column"
      >
        <div class="column-header">
          <span class="column-title">{{ column }}</span>
          <span class="column-count">{{ groupedEntries[column]?.length || 0 }}</span>
        </div>

        <draggable
          :list="groupedEntries[column] || []"
          group="kanban"
          item-key="id"
          class="column-content"
          ghost-class="card-ghost"
          @change="(evt: any) => onDragEnd(column, evt)"
        >
          <template #item="{ element: entry }">
            <div class="kanban-card" @click="pageStore.selectPage(entry.id)">
              <div class="card-icon">
                <span v-if="entry.icon">{{ entry.icon }}</span>
                <FileText v-else :size="14" />
              </div>
              <span class="card-title">{{ entry.title || 'Untitled' }}</span>
            </div>
          </template>
        </draggable>

        <button class="add-card-btn" @click="handleAddCard(column)">
          <Plus :size="14" />
          <span>New</span>
        </button>
      </div>

      <!-- No Status Column -->
      <div v-if="groupedEntries['_none']?.length > 0" class="kanban-column no-status">
        <div class="column-header">
          <span class="column-title">No Status</span>
          <span class="column-count">{{ groupedEntries['_none']?.length || 0 }}</span>
        </div>

        <draggable
          :list="groupedEntries['_none'] || []"
          group="kanban"
          item-key="id"
          class="column-content"
          ghost-class="card-ghost"
          @change="(evt: any) => onDragEnd('_none', evt)"
        >
          <template #item="{ element: entry }">
            <div class="kanban-card" @click="pageStore.selectPage(entry.id)">
              <div class="card-icon">
                <span v-if="entry.icon">{{ entry.icon }}</span>
                <FileText v-else :size="14" />
              </div>
              <span class="card-title">{{ entry.title || 'Untitled' }}</span>
            </div>
          </template>
        </draggable>
      </div>

      <!-- Add Column Button -->
      <button class="add-column-btn" @click="addColumn">
        <Plus :size="16" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.kanban-view {
  flex: 1;
  overflow-x: auto;
  padding: 20px;
}

.kanban-setup {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
}

.setup-message {
  text-align: center;
  color: var(--text-secondary);
}

.setup-message h3 {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 8px;
  color: var(--text-primary);
}

.setup-message p {
  font-size: 14px;
  margin-bottom: 16px;
}

.setup-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  background: var(--accent-color);
  color: white;
  border-radius: 6px;
  font-weight: 500;
}

.setup-btn:hover {
  opacity: 0.9;
}

.kanban-board {
  display: flex;
  gap: 12px;
  height: 100%;
  min-height: 400px;
}

.kanban-column {
  flex-shrink: 0;
  width: 280px;
  display: flex;
  flex-direction: column;
  background: var(--bg-secondary);
  border-radius: 8px;
  max-height: 100%;
}

.kanban-column.no-status {
  opacity: 0.7;
}

.column-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border-color);
}

.column-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.column-count {
  font-size: 12px;
  color: var(--text-tertiary);
  background: var(--bg-tertiary);
  padding: 2px 8px;
  border-radius: 10px;
}

.column-content {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
  min-height: 100px;
}

.kanban-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.kanban-card:hover {
  border-color: var(--accent-color);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.card-ghost {
  opacity: 0.5;
  background: var(--accent-color);
  border-color: var(--accent-color);
}

.card-icon {
  font-size: 16px;
  color: var(--text-tertiary);
}

.card-title {
  flex: 1;
  font-size: 14px;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.add-card-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 10px;
  margin: 8px;
  border-radius: 6px;
  font-size: 13px;
  color: var(--text-tertiary);
  transition: all 0.15s ease;
}

.add-card-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}

.add-column-btn {
  flex-shrink: 0;
  width: 44px;
  height: 44px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-secondary);
  border-radius: 8px;
  color: var(--text-tertiary);
  transition: all 0.15s ease;
}

.add-column-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}
</style>
