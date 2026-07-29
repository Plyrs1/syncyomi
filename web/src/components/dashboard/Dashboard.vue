<template>
  <div class="page-enter">
    <div class="ops-page">
      <div class="ops-topbar">
        <h1 class="ops-page-title">Sync History</h1>
        
        <div class="ops-topbar-actions">
          <div class="ops-seg">
            <button 
              class="ops-seg-btn" 
              :class="{ active: range === 1 }" 
              @click="range = 1"
            >24h</button>
            <button 
              class="ops-seg-btn" 
              :class="{ active: range === 7 }" 
              @click="range = 7"
            >7d</button>
            <button 
              class="ops-seg-btn" 
              :class="{ active: range === 30 }" 
              @click="range = 30"
            >30d</button>
          </div>
          
          <button class="ops-icon-btn" title="Refresh" @click="refetchAll">
            <svg viewBox="0 0 24 24"><path d="M17.65,6.35C16.2,4.9 14.21,4 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20C15.73,20 18.84,17.45 19.73,14H17.65C16.83,16.33 14.61,18 12,18A6,6 0 0,1 6,12A6,6 0 0,1 12,6C13.66,6 15.14,6.69 16.22,7.78L13,11H20V4L17.65,6.35Z" /></svg>
          </button>
        </div>
      </div>

      <div class="kpi-strip">
        <div class="kpi-cluster volume">
          <div class="kpi-item">
            <span class="kpi-label">Pulls</span>
            <div class="kpi-value">{{ stats?.total_pulls || 0 }} <span class="kpi-sub">{{ formatBytes(stats?.bytes_pulled || 0) }}</span></div>
          </div>
          <div class="kpi-item">
            <span class="kpi-label">Pushes</span>
            <div class="kpi-value">{{ stats?.total_pushes || 0 }} <span class="kpi-sub">{{ formatBytes(stats?.bytes_pushed || 0) }}</span></div>
          </div>
        </div>
        <div class="kpi-divider"></div>
        <div class="kpi-cluster health">
          <div class="kpi-item">
            <span class="kpi-label">Success</span>
            <div class="kpi-value">{{ stats?.success || 0 }}</div>
          </div>
          <div class="kpi-item">
            <span class="kpi-label">Not Modified</span>
            <div class="kpi-value">{{ stats?.not_modified || 0 }}</div>
          </div>
          <div class="kpi-item" :class="{ warn: (stats?.conflicts || 0) > 0 }">
            <span class="kpi-label">Conflicts</span>
            <div class="kpi-value">{{ stats?.conflicts || 0 }}</div>
          </div>
          <div class="kpi-item" :class="{ err: (stats?.failures || 0) > 0 }">
            <span class="kpi-label">Failures</span>
            <div class="kpi-value">{{ stats?.failures || 0 }}</div>
          </div>
        </div>
      </div>

      <div class="toolbar">
        <div class="view-controls">
          <div class="ops-seg">
            <button 
              class="ops-seg-btn" 
              :class="{ active: statsTab === 'history' }" 
              @click="setTab('history')"
            >History</button>
            <button 
              class="ops-seg-btn" 
              :class="{ active: statsTab === 'by-key' }" 
              :disabled="!stats?.by_key?.length"
              @click="setTab('by-key')"
            >By Key</button>
          </div>
          
          <div class="ops-seg">
            <button 
              class="ops-seg-btn" 
              :class="{ active: viewMode === 'timeline' }" 
              title="Timeline view"
              @click="setViewMode('timeline')"
            >
              <svg viewBox="0 0 24 24"><path d="M3 11h8V3H3v8zm2-6h4v4H5V5zM3 21h8v-8H3v8zm2-6h4v4H5v-4zM13 3v8h8V3h-8zm6 6h-4V5h4v4zM13 21h8v-8h-8v8zm2-6h4v4h-4v-4z"/></svg>
            </button>
            <button 
              class="ops-seg-btn" 
              :class="{ active: viewMode === 'table' }" 
              title="Table view"
              @click="setViewMode('table')"
            >
              <svg viewBox="0 0 24 24"><path d="M4 19h16v-2H4v2zm0-4h16v-2H4v2zm0-4h16V9H4v2zm0-6v2h16V5H4z"/></svg>
            </button>
          </div>
        </div>

        <div class="filters">
          <div class="filter-select-wrapper">
            <select v-model="filters.direction" class="filter-select">
              <option value="">Direction: All</option>
              <option value="pull">Pull</option>
              <option value="push">Push</option>
            </select>
            <svg class="select-icon" viewBox="0 0 24 24"><path d="M7,10L12,15L17,10H7Z" /></svg>
          </div>
          
          <div class="filter-select-wrapper">
            <select v-model="filters.result" class="filter-select">
              <option value="">Result: All</option>
              <option value="success">Success</option>
              <option value="not_modified">Not Modified</option>
              <option value="conflict">Conflict</option>
              <option value="not_found">Not Found</option>
              <option value="error">Error</option>
            </select>
            <svg class="select-icon" viewBox="0 0 24 24"><path d="M7,10L12,15L17,10H7Z" /></svg>
          </div>
          
          <div class="filter-input-wrapper">
            <input 
              v-model="filters.api_key_name" 
              type="text" 
              class="filter-input" 
              placeholder="API Key..."
            />
            <button v-if="filters.api_key_name" class="clear-input" @click="filters.api_key_name = ''">
              <svg viewBox="0 0 24 24"><path d="M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z" /></svg>
            </button>
          </div>
        </div>
      </div>

      <!-- Panel Content -->
      <div :key="panelKey" class="ops-fade-panel">
        
        <!-- HISTORY PANEL -->
        <div v-if="statsTab === 'history'">
          <div v-if="historyLoading" class="panel-msg">Loading...</div>
          <div v-else-if="!history?.items?.length" class="panel-msg">No sync history found for this period.</div>
          
          <template v-else>
            <!-- Timeline Mode -->
            <div v-if="viewMode === 'timeline'" class="timeline">
              
              <template v-for="(item, index) in history.items" :key="item.id">
                
                <!-- Day Header if changed -->
                <div v-if="index === 0 || formatDay(item.created_at) !== formatDay(history.items[index-1].created_at)" class="timeline-header">
                  {{ formatDay(item.created_at) }}
                </div>

                <div class="tl-item" :class="getResultColorClass(item.result)">
                  <div class="tl-icon" :class="item.direction">
                    <!-- push: arrow up into cloud; pull: arrow down from cloud -->
                    <svg v-if="item.direction === 'push'" viewBox="0 0 24 24"><path d="M9,16V10H5L12,3L19,10H15V16H9M5,20V18H19V20H5Z" /></svg>
                    <svg v-else viewBox="0 0 24 24"><path d="M9,8V14H5L12,21L19,14H15V8H9M5,4V6H19V4H5Z" /></svg>
                  </div>
                  
                  <div class="tl-main">
                    <div class="tl-title">
                      <span class="tl-action">{{ item.direction === 'pull' ? 'Pull to' : 'Push from' }}</span> 
                      <span class="tl-device">{{ item.device_name || (item.user_agent ? truncate(item.user_agent, 28) : 'Unknown device') }}</span>
                      <span class="tl-key">{{ item.api_key_name || 'Unknown key' }}</span>
                    </div>
                    <div class="tl-meta-right">
                      <span>{{ formatTime(item.created_at) }}</span>
                      <span class="status-badge" :class="getResultColorClass(item.result)">
                        {{ formatResultLabel(item.result) }} {{ item.status_code || '' }}
                      </span>
                    </div>
                  </div>
                  
                  <div class="tl-details">
                    <div class="tl-detail-item">
                      <svg viewBox="0 0 24 24"><path d="M11 15h2v2h-2zm0-8h2v6h-2zm.99-5C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8z"/></svg> 
                      {{ formatBytes(item.size_bytes) }}
                    </div>
                    <div class="tl-detail-item">
                      <svg viewBox="0 0 24 24"><path d="M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zM12.5 7H11v6l5.25 3.15.75-1.23-4.5-2.67z"/></svg> 
                      {{ item.duration_ms }}ms
                    </div>
                  </div>
                  
                  <div v-if="item.error" class="tl-error-msg">
                    {{ item.error }}
                  </div>
                </div>
              </template>

              <!-- Timeline Pagination -->
              <div v-if="history.total" class="pagination-footer">
                <div class="pagination-info">
                  Showing {{ pageOffset + 1 }} to {{ Math.min(pageOffset + limit, history.total) }} of {{ history.total }}
                </div>
                <div class="pagination-controls">
                  <button class="ops-icon-btn" :disabled="page <= 1" @click="page--">
                    <svg viewBox="0 0 24 24"><path d="M15.41,16.58L10.83,12L15.41,7.41L14,6L8,12L14,18L15.41,16.58Z" /></svg>
                  </button>
                  <span class="page-num">{{ page }}</span>
                  <button class="ops-icon-btn" :disabled="page >= Math.ceil(history.total / limit)" @click="page++">
                    <svg viewBox="0 0 24 24"><path d="M8.59,16.58L13.17,12L8.59,7.41L10,6L16,12L10,18L8.59,16.58Z" /></svg>
                  </button>
                </div>
              </div>
            </div>

            <!-- Table Mode -->
            <div v-else class="table-container">
              <table class="history-table">
                <thead>
                  <tr>
                    <th>Time</th>
                    <th>Direction</th>
                    <th>API Key</th>
                    <th>Result</th>
                    <th>Size</th>
                    <th>Duration</th>
                    <th>Device</th>
                    <th>Status</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="item in history.items" :key="item.id">
                    <td class="text-nowrap">{{ simplifyDate(item.created_at) }}</td>
                    <td>
                      <span class="chip" :class="item.direction">{{ item.direction }}</span>
                    </td>
                    <td class="font-mono">{{ item.api_key_name || 'Unknown' }}</td>
                    <td>
                      <span class="chip-tonal" :class="getResultColorClass(item.result)">
                        {{ formatResultLabel(item.result) }}
                      </span>
                    </td>
                    <td>{{ formatBytes(item.size_bytes) }}</td>
                    <td>{{ item.duration_ms }}ms</td>
                    <td>
                      <div v-if="item.device_name">{{ item.device_name }}</div>
                      <div v-else class="text-muted" :title="item.user_agent">
                        {{ truncate(item.user_agent || '', 20) }}
                      </div>
                    </td>
                    <td>{{ item.status_code }}</td>
                  </tr>
                </tbody>
              </table>

              <div v-if="history.total" class="pagination-footer mt-4">
                <div class="pagination-info">
                  Showing {{ pageOffset + 1 }} to {{ Math.min(pageOffset + limit, history.total) }} of {{ history.total }}
                </div>
                <div class="pagination-controls">
                  <button class="ops-icon-btn" :disabled="page <= 1" @click="page--">
                    <svg viewBox="0 0 24 24"><path d="M15.41,16.58L10.83,12L15.41,7.41L14,6L8,12L14,18L15.41,16.58Z" /></svg>
                  </button>
                  <span class="page-num">{{ page }}</span>
                  <button class="ops-icon-btn" :disabled="page >= Math.ceil(history.total / limit)" @click="page++">
                    <svg viewBox="0 0 24 24"><path d="M8.59,16.58L13.17,12L8.59,7.41L10,6L16,12L10,18L8.59,16.58Z" /></svg>
                  </button>
                </div>
              </div>
            </div>
          </template>
        </div>
        
        <!-- BY KEY PANEL -->
        <div v-else-if="statsTab === 'by-key'">
          <div v-if="!stats?.by_key?.length" class="panel-msg">
            No per-key data available
          </div>
          
          <template v-else>
            <!-- Timeline Mode (Cards) -->
            <div v-if="viewMode === 'timeline'" class="key-grid">
              <div v-for="key in stats.by_key" :key="key.api_key_name" class="key-card">
                <div class="key-info">
                  <h3 class="key-name">{{ key.api_key_name || 'Unnamed key' }}</h3>
                  <div v-if="key.last_activity" class="text-xs text-muted mt-1">
                    Last active: {{ formatDay(key.last_activity) }} {{ formatTime(key.last_activity) }}
                  </div>
                  
                  <div class="spark-bar mt-2" title="Pull vs Push volume">
                    <div class="spark-pull" :style="{ width: getPercent(key.bytes_pulled, key.bytes_pulled + key.bytes_pushed) + '%' }"></div>
                    <div class="spark-push" :style="{ width: getPercent(key.bytes_pushed, key.bytes_pulled + key.bytes_pushed) + '%' }"></div>
                  </div>
                  
                  <div class="key-bytes-meta mt-2 text-xs">
                    <span class="text-pull">↓ {{ formatBytes(key.bytes_pulled) }}</span>
                    <span class="mx-2 text-muted">|</span>
                    <span class="text-push">↑ {{ formatBytes(key.bytes_pushed) }}</span>
                  </div>
                </div>
                
                <div class="key-stats">
                  <div class="stat-mini">
                    <span class="lbl">Total</span>
                    <span class="val">{{ key.pulls + key.pushes }}</span>
                  </div>
                  <div class="stat-mini">
                    <span class="lbl">Success</span>
                    <span class="val success-text">{{ key.success }}</span>
                  </div>
                  <div class="stat-mini">
                    <span class="lbl">Conflict</span>
                    <span class="val" :class="key.conflicts > 0 ? 'warn-text' : ''">{{ key.conflicts }}</span>
                  </div>
                  <div class="stat-mini">
                    <span class="lbl">Error</span>
                    <span class="val" :class="key.failures > 0 ? 'err-text' : ''">{{ key.failures }}</span>
                  </div>
                </div>
              </div>
            </div>
            
            <!-- Table Mode -->
            <div v-else class="table-container">
              <table class="history-table">
                <thead>
                  <tr>
                    <th>API Key</th>
                    <th>Last Active</th>
                    <th class="text-right">Pulls</th>
                    <th class="text-right">Pushes</th>
                    <th class="text-right">Success</th>
                    <th class="text-right">Conflicts</th>
                    <th class="text-right">Failures</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="key in stats.by_key" :key="key.api_key_name">
                    <td class="font-mono">{{ key.api_key_name || 'Unnamed' }}</td>
                    <td>{{ key.last_activity ? simplifyDate(key.last_activity) : 'Never' }}</td>
                    <td class="text-right">{{ key.pulls }}</td>
                    <td class="text-right">{{ key.pushes }}</td>
                    <td class="text-right success-text">{{ key.success }}</td>
                    <td class="text-right" :class="key.conflicts > 0 ? 'warn-text' : ''">{{ key.conflicts }}</td>
                    <td class="text-right" :class="key.failures > 0 ? 'err-text' : ''">{{ key.failures }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
        </div>

      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch } from 'vue';
import { useQuery } from '@tanstack/vue-query';
import { APIClient } from '@/api/APIClient';
import { SyncDirection, SyncHistoryResult } from '@/types/SyncHistory';
import { simplifyDate, formatBytes } from '@/utils';

// View Mode: Default to timeline
const savedView = localStorage.getItem('syncViewMode');
const viewMode = ref<'timeline' | 'table'>(savedView === 'table' ? 'table' : 'timeline');

// Stats Tab
const statsTab = ref<'history' | 'by-key'>('history');
const panelKey = ref(0);

const range = ref(7); // days
const page = ref(1);
const limit = 50;

const filters = ref({
  direction: '' as SyncDirection | '',
  result: '' as SyncHistoryResult | '',
  api_key_name: '',
});

const pageOffset = computed(() => (page.value - 1) * limit);

const dateFrom = computed(() => {
  const d = new Date();
  d.setDate(d.getDate() - range.value);
  return d.toISOString();
});

const queryParams = computed(() => {
  return {
    from: dateFrom.value,
    direction: filters.value.direction,
    result: filters.value.result,
    api_key_name: filters.value.api_key_name,
  };
});

const historyParams = computed(() => {
  return {
    ...queryParams.value,
    limit,
    offset: pageOffset.value,
  };
});

const { 
  data: stats, 
  refetch: refetchStats 
} = useQuery({
  queryKey: ['sync-stats', queryParams],
  queryFn: () => APIClient.sync.stats(queryParams.value),
});

const { 
  data: history, 
  isLoading: historyLoading,
  refetch: refetchHistory 
} = useQuery({
  queryKey: ['sync-history', historyParams],
  queryFn: () => APIClient.sync.history(historyParams.value),
});

// Reset page when filters change
watch([range, filters], () => {
  page.value = 1;
}, { deep: true });

// Persist view mode preference
watch(viewMode, (newVal) => {
  localStorage.setItem('syncViewMode', newVal);
});

function setTab(tab: 'history' | 'by-key') {
  if (statsTab.value !== tab) {
    statsTab.value = tab;
    panelKey.value++;
  }
}

function setViewMode(mode: 'timeline' | 'table') {
  if (viewMode.value !== mode) {
    viewMode.value = mode;
    panelKey.value++;
  }
}

function refetchAll() {
  refetchStats();
  refetchHistory();
}

function getResultColorClass(result: string) {
  switch (result) {
    case 'success': return 'success';
    case 'not_modified': return 'not_modified';
    case 'conflict': return 'conflict';
    case 'error': return 'error';
    case 'not_found': return 'not_modified'; // mapped visually
    default: return '';
  }
}

function formatResultLabel(result: string) {
  switch (result) {
    case 'success': return 'Success';
    case 'not_modified': return 'Unchanged';
    case 'conflict': return 'Conflict';
    case 'error': return 'Error';
    case 'not_found': return 'Not Found';
    default: return result.replace('_', ' ');
  }
}

function truncate(str: string, n: number) {
  return (str.length > n) ? str.slice(0, n - 1) + '...' : str;
}

function formatDay(dateStr: string) {
  const date = new Date(dateStr);
  const today = new Date();
  const yesterday = new Date(today);
  yesterday.setDate(yesterday.getDate() - 1);
  
  if (date.toDateString() === today.toDateString()) return 'Today';
  if (date.toDateString() === yesterday.toDateString()) return 'Yesterday';
  
  return date.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
}

function formatTime(dateStr: string) {
  return new Date(dateStr).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
}

function getPercent(part: number, total: number) {
  if (total === 0) return 0;
  return Math.round((part / total) * 100);
}
</script>

<style scoped>
/* Topbar Layout adjustments */
.ops-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1.5rem;
  flex-wrap: wrap;
  gap: 1rem;
}

.ops-page-title {
  margin-bottom: 0 !important;
}

.ops-topbar-actions {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.ops-icon-btn {
  background: transparent;
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  color: rgba(var(--v-theme-on-surface), 0.7);
  width: 32px;
  height: 32px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s;
}
.ops-icon-btn:hover {
  background-color: rgb(var(--v-theme-surface));
  color: rgb(var(--v-theme-on-surface));
}
.ops-icon-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.ops-icon-btn svg {
  width: 1.25rem;
  height: 1.25rem;
  fill: currentColor;
}

/* KPI Strip */
.kpi-strip {
  background-color: rgb(var(--v-theme-surface));
  border-radius: 12px;
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  display: flex;
  margin-bottom: 1.5rem;
  overflow: hidden;
}

.kpi-cluster {
  display: flex;
  padding: 1.25rem;
  gap: 2rem;
}

.kpi-cluster.volume {
  flex: 0 0 auto;
  background-color: rgba(var(--v-theme-primary), 0.05);
}

.kpi-cluster.health {
  flex: 1 1 auto;
}

.kpi-divider {
  width: 1px;
  background-color: rgba(var(--v-theme-on-surface), 0.12);
  margin: 1.25rem 0;
}

.kpi-item {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.kpi-label {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  color: rgba(var(--v-theme-on-surface), 0.7);
  font-weight: 600;
}

.kpi-value {
  font-size: 1.5rem;
  font-weight: 500;
  line-height: 1;
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
}

.kpi-sub {
  font-size: 0.8125rem;
  color: rgba(var(--v-theme-on-surface), 0.5);
  font-weight: 400;
}

.kpi-item.warn .kpi-value { color: rgb(var(--v-theme-warning)); }
.kpi-item.err .kpi-value { color: rgb(var(--v-theme-error)); }

/* Unified Toolbar */
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid rgba(var(--v-theme-on-surface), 0.05);
  flex-wrap: wrap;
  gap: 1rem;
}

.view-controls {
  display: flex;
  gap: 1rem;
}

.view-controls svg {
  width: 1.25rem;
  height: 1.25rem;
  fill: currentColor;
}

.ops-seg-btn svg {
  width: 18px;
  height: 18px;
  display: block;
}

.ops-seg-btn.active {
  background-color: rgba(255,255,255,0.1) !important;
  color: rgb(var(--v-theme-on-surface)) !important;
  box-shadow: 0 1px 3px rgba(0,0,0,0.2);
}

/* Filters */
.filters {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  flex-wrap: wrap;
}

.filter-select-wrapper, .filter-input-wrapper {
  position: relative;
  background-color: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 16px;
  display: flex;
  align-items: center;
  transition: border-color 0.2s;
}

.filter-select-wrapper:hover, .filter-input-wrapper:hover, .filter-input-wrapper:focus-within {
  border-color: rgba(var(--v-theme-on-surface), 0.5);
}

.filter-select {
  appearance: none;
  background: transparent;
  border: none;
  color: rgba(var(--v-theme-on-surface), 0.7);
  padding: 0.375rem 2rem 0.375rem 0.75rem;
  font-size: 0.8125rem;
  cursor: pointer;
  outline: none;
}
.filter-select option {
  background: rgb(var(--v-theme-surface));
  color: rgb(var(--v-theme-on-surface));
}

.select-icon {
  position: absolute;
  right: 0.5rem;
  width: 1.25rem;
  height: 1.25rem;
  fill: rgba(var(--v-theme-on-surface), 0.7);
  pointer-events: none;
}

.filter-input {
  background: transparent;
  border: none;
  color: rgb(var(--v-theme-on-surface));
  padding: 0.375rem 2rem 0.375rem 0.75rem;
  font-size: 0.8125rem;
  outline: none;
  width: 140px;
}
.filter-input::placeholder { color: rgba(var(--v-theme-on-surface), 0.5); }

.clear-input {
  position: absolute;
  right: 0.25rem;
  background: transparent;
  border: none;
  color: rgba(var(--v-theme-on-surface), 0.5);
  cursor: pointer;
  padding: 0.25rem;
  display: flex;
}
.clear-input:hover { color: rgb(var(--v-theme-on-surface)); }
.clear-input svg { width: 1rem; height: 1rem; fill: currentColor; }

/* Timeline */
.timeline {
  position: relative;
  padding-left: 2rem;
  margin-top: 1rem;
}

.timeline::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 11px;
  width: 2px;
  background-color: rgba(var(--v-theme-on-surface), 0.12);
  z-index: 0;
}

.timeline-header {
  font-size: 0.8125rem;
  font-weight: 600;
  color: rgba(var(--v-theme-on-surface), 0.5);
  text-transform: uppercase;
  letter-spacing: 1px;
  margin: 2rem 0 1rem -2rem;
  padding-left: 2rem;
  position: relative;
}
.timeline-header:first-child { margin-top: 0; }

.timeline-header::before {
  content: '';
  position: absolute;
  left: 8px;
  top: 50%;
  transform: translateY(-50%);
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: rgb(var(--v-theme-background));
  border: 2px solid rgba(var(--v-theme-on-surface), 0.12);
  z-index: 1;
}

.tl-item {
  position: relative;
  background-color: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 12px;
  padding: 1rem;
  margin-bottom: 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  transition: background-color 0.15s ease, border-color 0.15s ease;
  border-left: 3px solid transparent;
}
/* Subtle on-surface wash — works in dark (slight lift) and light (slight dim) */
.tl-item:hover {
  background-color: color-mix(
    in srgb,
    rgb(var(--v-theme-on-surface)) 5%,
    rgb(var(--v-theme-surface))
  );
  border-color: rgba(var(--v-theme-on-surface), 0.16);
}

.tl-item.success { border-left-color: rgb(var(--v-theme-success)); }
.tl-item.not_modified { border-left-color: rgba(var(--v-theme-on-surface), 0.5); }
.tl-item.conflict { border-left-color: rgb(var(--v-theme-warning)); }
.tl-item.error { border-left-color: rgb(var(--v-theme-error)); }

.tl-icon {
  position: absolute;
  left: -2rem;
  top: 1.25rem;
  width: 24px;
  height: 24px;
  background-color: rgb(var(--v-theme-background));
  border: 2px solid rgb(var(--v-theme-surface-variant));
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1;
  color: rgba(var(--v-theme-on-surface), 0.7);
}
.tl-icon svg { width: 0.875rem; height: 0.875rem; fill: currentColor; }
.tl-icon.pull { transform: rotate(90deg); }
.tl-icon.push { transform: rotate(-90deg); }

.tl-main {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 1rem;
}

.tl-title {
  font-size: 0.9375rem;
  font-weight: 500;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.tl-action { color: rgba(var(--v-theme-on-surface), 0.7); font-weight: 400; }
.tl-key { color: rgb(var(--v-theme-secondary)); font-family: monospace; }
.tl-device { color: rgba(var(--v-theme-on-surface), 0.7); font-size: 0.8125rem; }

.tl-meta-right {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  font-size: 0.8125rem;
  color: rgba(var(--v-theme-on-surface), 0.5);
  white-space: nowrap;
}

.status-badge {
  font-size: 0.6875rem;
  font-weight: 600;
  padding: 0.125rem 0.375rem;
  border-radius: 4px;
  text-transform: uppercase;
}
.status-badge.success { background: rgba(var(--v-theme-success), 0.1); color: rgb(var(--v-theme-success)); }
.status-badge.not_modified { background: rgb(var(--v-theme-surface-variant)); color: rgba(var(--v-theme-on-surface), 0.7); }
.status-badge.conflict { background: rgba(var(--v-theme-warning), 0.1); color: rgb(var(--v-theme-warning)); }
.status-badge.error { background: rgba(var(--v-theme-error), 0.1); color: rgb(var(--v-theme-error)); }

.tl-details {
  font-size: 0.8125rem;
  color: rgba(var(--v-theme-on-surface), 0.7);
  display: flex;
  gap: 1rem;
}
.tl-detail-item {
  display: flex;
  align-items: center;
  gap: 0.375rem;
}
.tl-detail-item svg { width: 1.125rem; height: 1.125rem; fill: currentColor; }

.tl-error-msg {
  margin-top: 0.5rem;
  padding: 0.5rem 0.75rem;
  background: rgba(var(--v-theme-error), 0.05);
  border-left: 2px solid rgb(var(--v-theme-error));
  border-radius: 0 4px 4px 0;
  font-size: 0.8125rem;
  font-family: monospace;
  color: rgb(var(--v-theme-error));
  word-break: break-all;
}

/* Key Grid */
.key-grid {
  display: grid;
  gap: 1rem;
}

.key-card {
  background-color: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 12px;
  padding: 1.25rem;
  display: flex;
  align-items: center;
  gap: 2rem;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}
.key-card:hover {
  background-color: color-mix(
    in srgb,
    rgb(var(--v-theme-on-surface)) 5%,
    rgb(var(--v-theme-surface))
  );
  border-color: rgba(var(--v-theme-on-surface), 0.16);
}

.key-info {
  flex: 1;
  min-width: 200px;
}
.key-name {
  font-family: monospace;
  color: rgb(var(--v-theme-secondary));
  font-size: 1rem;
  font-weight: 600;
  margin: 0 0 0.5rem 0;
}

.key-bytes-meta {
  display: flex;
  align-items: center;
}
.text-xs { font-size: 0.75rem; }
.text-pull { color: rgb(var(--v-theme-primary)); }
.text-push { color: rgb(var(--v-theme-secondary)); }
.text-muted { color: rgba(var(--v-theme-on-surface), 0.5); }

.key-stats {
  display: flex;
  gap: 2rem;
}

.stat-mini {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  min-width: 50px;
}
.stat-mini .lbl { font-size: 0.6875rem; color: rgba(var(--v-theme-on-surface), 0.5); text-transform: uppercase; }
.stat-mini .val { font-size: 1.125rem; font-weight: 500; }

.spark-bar {
  width: 100px;
  height: 6px;
  background: rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 3px;
  overflow: hidden;
  display: flex;
}
.spark-pull { background: rgb(var(--v-theme-primary)); transition: width 0.3s ease; }
.spark-push { background: rgb(var(--v-theme-secondary)); transition: width 0.3s ease; }

.success-text { color: rgb(var(--v-theme-success)); }
.warn-text { color: rgb(var(--v-theme-warning)); }
.err-text { color: rgb(var(--v-theme-error)); }

/* Tables */
.table-container {
  overflow-x: auto;
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 12px;
}
.history-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}
.history-table th {
  text-align: left;
  padding: 0.75rem 1rem;
  font-weight: 600;
  color: rgba(var(--v-theme-on-surface), 0.7);
  border-bottom: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  background: rgb(var(--v-theme-surface-variant));
}
.history-table td {
  padding: 0.75rem 1rem;
  border-bottom: 1px solid rgba(var(--v-theme-on-surface), 0.05);
}
.history-table tbody tr:hover {
  background: color-mix(
    in srgb,
    rgb(var(--v-theme-on-surface)) 4%,
    transparent
  );
}
.history-table .text-right { text-align: right; }
.history-table .text-nowrap { white-space: nowrap; }

.chip {
  display: inline-flex;
  padding: 0.125rem 0.5rem;
  border-radius: 12px;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
}
.chip.pull { background: rgba(24, 103, 192, 0.2); color: rgb(var(--v-theme-primary)); }
.chip.push { background: rgba(92, 187, 246, 0.2); color: rgb(var(--v-theme-secondary)); }

.chip-tonal {
  display: inline-flex;
  padding: 0.125rem 0.5rem;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 500;
}
.chip-tonal.success { background: rgba(var(--v-theme-success), 0.1); color: rgb(var(--v-theme-success)); }
.chip-tonal.not_modified { background: rgb(var(--v-theme-surface-variant)); color: rgba(var(--v-theme-on-surface), 0.7); }
.chip-tonal.conflict { background: rgba(var(--v-theme-warning), 0.1); color: rgb(var(--v-theme-warning)); }
.chip-tonal.error { background: rgba(var(--v-theme-error), 0.1); color: rgb(var(--v-theme-error)); }

/* Utilities */
.panel-msg {
  text-align: center;
  padding: 3rem;
  color: rgba(var(--v-theme-on-surface), 0.5);
  font-size: 0.9375rem;
}
.font-mono { font-family: monospace; }
.mt-2 { margin-top: 0.5rem; }
.mt-4 { margin-top: 1rem; }
.mx-2 { margin-left: 0.5rem; margin-right: 0.5rem; }

/* Pagination */
.pagination-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.5rem 1rem;
  flex-wrap: wrap;
  gap: 1rem;
}
.pagination-info { font-size: 0.8125rem; color: rgba(var(--v-theme-on-surface), 0.5); }
.pagination-controls { display: flex; align-items: center; gap: 0.5rem; }
.page-num { font-size: 0.875rem; font-weight: 500; min-width: 2rem; text-align: center; }

/* Responsive */
@media (max-width: 768px) {
  .kpi-strip { flex-direction: column; }
  .kpi-divider { width: auto; height: 1px; margin: 0 1.25rem; }
  .kpi-cluster { flex-wrap: wrap; gap: 1rem; }
  .kpi-item { flex: 1 1 40%; }
  
  .toolbar { flex-direction: column; align-items: flex-start; }
  .filters { flex-wrap: wrap; width: 100%; }
  .filter-select-wrapper { flex: 1 1 calc(50% - 0.5rem); min-width: 140px; }
  .filter-input-wrapper { flex: 1 1 100%; width: 100%; }
  .filter-input { width: 100%; }
  
  .view-controls { width: 100%; justify-content: space-between; }
  
  .tl-main { flex-direction: column; gap: 0.5rem; }
  .key-card { flex-direction: column; align-items: flex-start; gap: 1rem; }
  .key-stats { flex-wrap: wrap; gap: 1rem; width: 100%; justify-content: space-between; }
}
</style>
