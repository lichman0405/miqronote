<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  items: any[]
  command: (item: any) => void
}>()

const selectedIndex = ref(0)

watch(() => props.items, () => {
  selectedIndex.value = 0
})

const selectItem = (index: number) => {
  const item = props.items[index]
  if (item) {
    props.command(item)
  }
}

defineExpose({
  onKeyDown: (e: KeyboardEvent) => {
    if (e.key === 'ArrowUp') {
      selectedIndex.value = ((selectedIndex.value + props.items.length - 1) % props.items.length)
      return true
    }
    if (e.key === 'ArrowDown') {
      selectedIndex.value = ((selectedIndex.value + 1) % props.items.length)
      return true
    }
    if (e.key === 'Enter') {
      selectItem(selectedIndex.value)
      return true
    }
    return false
  },
})
</script>

<template>
  <div class="slash-menu">
    <div v-if="!items.length" class="no-results">
      No matching commands
    </div>
    <template v-else>
      <button
        v-for="(item, index) in items" 
        :key="index"
        @click="selectItem(index)"
        @mouseenter="selectedIndex = index"
        class="menu-item"
        :class="{ 'selected': index === selectedIndex }"
      >
        <div class="item-icon">
          <component :is="item.icon" :size="18" />
        </div>
        <div class="item-content">
          <span class="item-title">{{ item.title }}</span>
          <span class="item-description">{{ item.description }}</span>
        </div>
      </button>
    </template>
  </div>
</template>

<style scoped>
.slash-menu {
  min-width: 280px;
  max-height: 360px;
  overflow-y: auto;
  padding: 6px;
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #e8e8e8);
  border-radius: 10px;
  box-shadow: 
    0 0 0 1px rgba(0, 0, 0, 0.04),
    0 8px 32px rgba(0, 0, 0, 0.12);
}

.no-results {
  padding: 12px 16px;
  font-size: 13px;
  color: var(--text-tertiary, #9b9a97);
  text-align: center;
}

.menu-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 10px;
  border-radius: 6px;
  text-align: left;
  transition: all 0.1s ease;
}

.menu-item:hover,
.menu-item.selected {
  background: var(--bg-tertiary, #f1f1f0);
}

.item-icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-secondary, #f7f6f3);
  border: 1px solid var(--border-color, #e8e8e8);
  border-radius: 8px;
  color: var(--text-secondary, #787774);
  flex-shrink: 0;
}

.menu-item.selected .item-icon,
.menu-item:hover .item-icon {
  background: var(--bg-primary, #ffffff);
  border-color: var(--accent-color, #6366f1);
  color: var(--accent-color, #6366f1);
}

.item-content {
  flex: 1;
  min-width: 0;
}

.item-title {
  display: block;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary, #37352f);
}

.item-description {
  display: block;
  font-size: 12px;
  color: var(--text-tertiary, #9b9a97);
  margin-top: 1px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
