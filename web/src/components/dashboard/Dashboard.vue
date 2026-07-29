<template>
  <div>
    <!-- Header Row -->
    <v-row class="mb-4 align-center" no-gutters>
      <v-col cols="auto">
        <h1 class="text-h4">Sync history</h1>
      </v-col>
      <v-col cols="auto" class="d-flex justify-end align-center gap-2 ml-auto">
        <!-- View Toggle Buttons -->
        <v-btn-toggle 
          v-model="viewMode" 
          rounded 
          density="comfortable" 
          variant="outlined"
          class="mr-3"
        >
          <v-tooltip text="Timeline view" location="bottom">
            <template #activator="{ props }">
              <v-btn 
                :value="'timeline'" 
                v-bind="props" 
                size="small"
                prepend-icon="mdi-format-list-bulleted"
              >
                Timeline
              </v-btn>
            </template>
          </v-tooltip>
          
          <v-tooltip text="Table view" location="bottom">
            <template #activator="{ props }">
              <v-btn 
                :value="'table'" 
                v-bind="props" 
                size="small"
                prepend-icon="mdi-table-eye"
              >
                Table
              </v-btn>
            </template>
          </v-tooltip>
        </v-btn-toggle>
        
        <!-- Refresh Button -->
        <v-btn icon="mdi-refresh" variant="text" @click="refetchAll"></v-btn>
      </v-col>
    </v-row>
    
    <!-- Filter Row -->
    <v-container fluid>
      <v-row class="mb-4" no-gutters>
        <v-col cols="12" sm="12" md="auto" class="d-flex flex-wrap gap-2 d-md-none">
          <!-- Mobile: Always visible range selector -->
          <v-select
            v-model="range"
            :items="[
              { title: 'Last 24 hours', value: 1 },
              { title: 'Last 7 days', value: 7 },
              { title: 'Last 30 days', value: 30 },
            ]"
            density="compact"
            hide-details
            variant="outlined"
            style="max-width: 160px"
            label="Time range"
          ></v-select>
          
          <v-btn 
            icon="mdi-filter-variant" 
            variant="outlined" 
            density="compact"
            @click="showFiltersMobile = !showFiltersMobile"
          ></v-btn>
        </v-col>
        
        <v-col cols="12" sm="12" class="d-none d-md-flex flex-wrap gap-2">
          <v-row>
            <v-col>
              <!-- Desktop: All filters always visible -->
              <v-select
              v-model="range"
              :items="[
                { title: 'Last 24 hours', value: 1 },
                { title: 'Last 7 days', value: 7 },
                { title: 'Last 30 days', value: 30 },
              ]"
              density="compact"
              hide-details
              variant="outlined"
              label="Time range"
              ></v-select>
            </v-col>
            <v-col>
              <v-select
                v-model="filters.direction"
                :items="[
                  { title: 'All Directions', value: '' },
                  { title: 'Pull', value: 'pull' },
                  { title: 'Push', value: 'push' }
                ]"
                density="compact"
                hide-details
                variant="outlined"
                label="Direction"
              ></v-select>
            </v-col>
            <v-col>
              <v-select
                v-model="filters.result"
                :items="[
                  { title: 'All Results', value: '' },
                  { title: 'Success', value: 'success' },
                  { title: 'Not modified', value: 'not_modified' },
                  { title: 'Conflict', value: 'conflict' },
                  { title: 'Not found', value: 'not_found' },
                  { title: 'Error', value: 'error' }
                ]"
                density="compact"
                hide-details
                variant="outlined"
                label="Result"
              ></v-select>
            </v-col>
            <v-col lg=6>
              <v-text-field
                v-model="filters.api_key_name"
                placeholder="Filter by API key"
                density="compact"
                hide-details
                variant="outlined"
                clearable
                label="API Key"
              ></v-text-field>
            </v-col>
          </v-row>
          


        </v-col>
      </v-row>
      
    </v-container>
    <!-- Mobile Filter Drawer -->
    <v-expand-transition v-if="showFiltersMobile && $vuetify.display.smAndDown">
      <v-card variant="outlined" class="mx-2 mb-4">
        <v-card-text class="pa-3">
          <v-row no-gutters class="gap-2">
            <v-col cols="6">
              <v-select
                v-model="range"
                :items="[
                  { title: 'Last 24 hourssssssss', value: 1 },
                  { title: 'Last 7 days', value: 7 },
                  { title: 'Last 30 days', value: 30 },
                ]"
                density="compact"
                hide-details
                variant="outlined"
                label="Time range"
              ></v-select>
            </v-col>
            <v-col cols="6">
              <v-select
                v-model="filters.direction"
                :items="[
                  { title: 'All Directions', value: '' },
                  { title: 'Pull', value: 'pull' },
                  { title: 'Push', value: 'push' }
                ]"
                density="compact"
                hide-details
                variant="outlined"
                label="Direction"
              ></v-select>
            </v-col>
            <v-col cols="6">
              <v-select
                v-model="filters.result"
                :items="[
                  { title: 'All Results', value: '' },
                  { title: 'Success', value: 'success' },
                  { title: 'Not modified', value: 'not_modified' },
                  { title: 'Conflict', value: 'conflict' },
                  { title: 'Not found', value: 'not_found' },
                  { title: 'Error', value: 'error' }
                ]"
                density="compact"
                hide-details
                variant="outlined"
                label="Result"
              ></v-select>
            </v-col>
            <v-col cols="6">
              <v-text-field
                v-model="filters.api_key_name"
                placeholder="Filter by API key"
                density="compact"
                hide-details
                variant="outlined"
                clearable
                label="API Key"
              ></v-text-field>
            </v-col>
            <v-col cols="12" class="text-right">
              <v-btn color="primary" density="compact" @click="showFiltersMobile = false">Apply Filters</v-btn>
            </v-col>
          </v-row>
        </v-card-text>
      </v-card>
    </v-expand-transition>
    
    <!-- Stat Cards: Always Visible Overview -->
    <v-container fluid class="pa-0">
    <v-row dense class="mb-6">
        <!-- Stat Card: Pulls -->
        <v-col cols="6" sm="6" md="4" lg="2">
          <v-card variant="tonal" color="info" height="100%" style="border-radius: 12px; min-height: 90px;">
            <v-card-text class="py-3 px-4 h-full text-center">
              <div class="d-flex align-center mb-1 justify-center">
                <v-icon size="small" class="mr-1">mdi-download</v-icon>
                <div class="text-overline">Pulls</div>
              </div>
              <div class="text-h5">{{ stats?.total_pulls || 0 }}</div>
              <div class="text-caption text-medium-emphasis mt-1">{{ formatBytes(stats?.bytes_pulled || 0) }}</div>
            </v-card-text>
          </v-card>
        </v-col>
      
      <!-- Stat Card: Pushes -->
      <v-col cols="6" sm="6" md="4" lg="2">
        <v-card variant="tonal" color="primary" height="100%" style="border-radius: 12px; min-height: 90px;">
          <v-card-text class="py-3 px-4 h-full text-center">
            <div class="d-flex align-center mb-1 justify-center">
              <v-icon size="small" class="mr-1">mdi-upload</v-icon>
              <div class="text-overline">Pushes</div>
            </div>
            <div class="text-h5">{{ stats?.total_pushes || 0 }}</div>
            <div class="text-caption text-medium-emphasis mt-1">{{ formatBytes(stats?.bytes_pushed || 0) }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      
      <!-- Stat Card: Success -->
      <v-col cols="6" sm="6" md="4" lg="2">
        <v-card variant="tonal" color="success" height="100%" style="border-radius: 12px; min-height: 90px;">
          <v-card-text class="py-3 px-4 h-full text-center">
            <div class="d-flex align-center mb-1 justify-center">
              <v-icon size="small" class="mr-1">mdi-check-circle</v-icon>
              <div class="text-overline">Success</div>
            </div>
            <div class="text-h5">{{ stats?.success || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      
      <!-- Stat Card: Not Modified -->
      <v-col cols="6" sm="6" md="4" lg="2">
        <v-card variant="tonal" color="secondary" height="100%" style="border-radius: 12px; min-height: 90px;">
          <v-card-text class="py-3 px-4 h-full text-center">
            <div class="d-flex align-center mb-1 justify-center">
              <v-icon size="small" class="mr-1">mdi-pause-circle-outline</v-icon>
              <div class="text-overline">Not Modified</div>
            </div>
            <div class="text-h5">{{ stats?.not_modified || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      
      <!-- Stat Card: Conflicts -->
      <v-col cols="6" sm="6" md="4" lg="2">
        <v-card variant="tonal" color="warning" height="100%" style="border-radius: 12px; min-height: 90px;">
          <v-card-text class="py-3 px-4 h-full text-center">
            <div class="d-flex align-center mb-1 justify-center">
              <v-icon size="small" class="mr-1">mdi-alert</v-icon>
              <div class="text-overline">Conflicts</div>
            </div>
            <div class="text-h5">{{ stats?.conflicts || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      
      <!-- Stat Card: Failures -->
      <v-col cols="6" sm="6" md="4" lg="2">
        <v-card variant="tonal" color="error" height="100%" style="border-radius: 12px; min-height: 90px;">
          <v-card-text class="py-3 px-4 h-full text-center">
            <div class="d-flex align-center mb-1 justify-center">
              <v-icon size="small" class="mr-1">mdi-close-circle</v-icon>
              <div class="text-overline">Failures</div>
            </div>
            <div class="text-h5">{{ stats?.failures || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
    
    </v-container>

    <!-- Tabbed Panel: Sync History | Per-Key Activity -->
    <v-card>
      <v-tabs v-model="statsTab" align-tabs="start" background-color="primary">
        <v-tab value="history">Sync History</v-tab>
        <v-tab :disabled="!stats?.by_key?.length" value="by-key">Per-Key Activity</v-tab>
      </v-tabs>
      
      <v-window v-model="statsTab">
        <!-- Tab 1: Sync History -->
        <v-window-item value="history">
          <div v-if="viewMode === 'timeline'" class="history-timeline pa-3">
            <div v-if="historyLoading" class="text-center py-8">
              <v-progress-circular indeterminate color="primary"></v-progress-circular>
            </div>

            <div
              v-else-if="!history?.items?.length"
              class="text-center text-medium-emphasis py-8"
            >
              No sync history found for this period.
            </div>

            <div
              v-for="item in history?.items"
              :key="item.id"
              class="timeline-entry mb-3"
              :class="`timeline-entry--${item.result}`"
            >
              <div class="timeline-entry__rail">
                <div
                  class="timeline-entry__icon"
                  :class="item.direction === 'pull' ? 'timeline-entry__icon--pull' : 'timeline-entry__icon--push'"
                >
                  <v-icon size="20">
                    {{ item.direction === 'pull' ? 'mdi-download' : 'mdi-upload' }}
                  </v-icon>
                </div>
              </div>

              <div class="timeline-entry__body">
                <div class="timeline-entry__top">
                  <div class="d-flex flex-wrap align-center ga-2">
                    <v-chip
                      size="small"
                      variant="flat"
                      :color="item.direction === 'pull' ? 'info' : 'primary'"
                      class="font-weight-medium"
                    >
                      <v-icon start size="16">
                        {{ item.direction === 'pull' ? 'mdi-download' : 'mdi-upload' }}
                      </v-icon>
                      {{ item.direction === 'pull' ? 'Pull' : 'Push' }}
                    </v-chip>

                    <v-chip
                      size="small"
                      variant="tonal"
                      :color="getResultColor(item.result)"
                      class="font-weight-medium"
                    >
                      <v-icon start size="16">{{ getResultIcon(item.result) }}</v-icon>
                      {{ formatResultLabel(item.result) }}
                    </v-chip>

                    <v-chip
                      v-if="item.status_code"
                      size="small"
                      variant="outlined"
                      :color="getStatusCodeColor(item.status_code)"
                      class="font-weight-medium font-mono"
                    >
                      {{ item.status_code }}
                    </v-chip>
                  </div>

                  <div class="text-caption text-medium-emphasis text-no-wrap">
                    {{ simplifyDate(item.created_at) }}
                  </div>
                </div>

                <div class="timeline-entry__meta mt-2">
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" class="mr-1">mdi-key-variant</v-icon>
                    <span>{{ item.api_key_name || 'Unknown key' }}</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" class="mr-1">mdi-harddisk</v-icon>
                    <span>{{ formatBytes(item.size_bytes) }}</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" class="mr-1">mdi-timer-outline</v-icon>
                    <span>{{ item.duration_ms }}ms</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" class="mr-1">mdi-cellphone</v-icon>
                    <span
                      :title="!item.device_name ? item.user_agent : undefined"
                    >
                      {{
                        item.device_name ||
                        (item.user_agent
                          ? truncate(item.user_agent, 28)
                          : 'Unknown device')
                      }}
                    </span>
                  </div>
                </div>

                <div
                  v-if="item.error"
                  class="timeline-entry__error mt-2 text-caption"
                >
                  <v-icon size="14" color="error" class="mr-1">mdi-alert-circle</v-icon>
                  {{ item.error }}
                </div>
              </div>
            </div>

            <template v-if="history?.total && !historyLoading">
              <v-divider class="mt-2"></v-divider>
              <div class="pa-4 d-flex flex-wrap align-center justify-space-between ga-2">
                <div class="text-body-2 text-medium-emphasis">
                  Showing {{ pageOffset + 1 }} to
                  {{ Math.min(pageOffset + limit, history.total) }} of
                  {{ history.total }} entries
                </div>
                <v-pagination
                  v-model="page"
                  :length="Math.ceil(history.total / limit)"
                  :total-visible="5"
                  density="comfortable"
                ></v-pagination>
              </div>
            </template>
          </div>
          
          <div v-else>
            <!-- Table View -->
            <v-container fluid class="pa-3">
              <v-data-table
                :headers="tableHeaders"
                :items="history?.items"
                :loading="historyLoading"
                :items-per-page="limit"
                show-select
                :height="500"
                class="sync-history-table elevation-1"
                style="border-radius: 12px; overflow: hidden;"
              >
                <template #item.direction="{ item }">
                  <v-chip
                    :color="item.direction === 'pull' ? 'info' : 'primary'"
                    size="small"
                    variant="flat"
                    class="text-uppercase"
                  >
                    {{ item.direction }}
                  </v-chip>
                </template>
                
                <template #item.result="{ item }">
                  <v-chip
                    :color="getResultColor(item.result)"
                    size="small"
                    variant="tonal"
                  >
                    {{ item.result.replace('_', ' ') }}
                  </v-chip>
                </template>
                
                <template #item.size="{ item }">
                  {{ formatBytes(item.size_bytes) }}
                </template>
                
                <template #item.device="{ item }">
                  <div v-if="item.device_name">{{ item.device_name }}</div>
                  <div class="text-caption text-medium-emphasis" v-if="!item.device_name && item.user_agent" :title="item.user_agent">
                    {{ truncate(item.user_agent, 20) }}
                  </div>
                </template>
                
                <template #item.noData>
                  <tr>
                    <td colspan="8" class="text-center pa-4 text-medium-emphasis">
                      No sync history found for this period.
                    </td>
                  </tr>
                </template>
              </v-data-table>
              
              <!-- Pagination -->
              <v-divider></v-divider>
              <div class="pa-4 d-flex align-center justify-space-between" v-if="history?.total && !historyLoading">
                <div class="text-body-2 text-medium-emphasis">
                  Showing {{ pageOffset + 1 }} to {{ Math.min(pageOffset + limit, history.total) }} of {{ history.total }} entries
                </div>
                <v-pagination
                  v-model="page"
                  :length="Math.ceil(history.total / limit)"
                  :total-visible="5"
                  density="comfortable"
                  @update:model-value="handlePageChange"
                ></v-pagination>
              </div>
            </v-container>
          </div>
        </v-window-item>
        
        <!-- Tab 2: Per-Key Activity -->
        <v-window-item value="by-key">
          <div v-if="!stats?.by_key?.length" class="text-center text-medium-emphasis py-8">
            No per-key data available
          </div>

          <!-- Per-key timeline -->
          <div v-else-if="viewMode === 'timeline'" class="history-timeline pa-3">
            <div
              v-for="key in stats.by_key"
              :key="key.api_key_name"
              class="timeline-entry key-timeline-entry mb-3"
            >
              <div class="timeline-entry__rail">
                <div class="timeline-entry__icon timeline-entry__icon--key">
                  <v-icon size="20">mdi-key-variant</v-icon>
                </div>
              </div>

              <div class="timeline-entry__body">
                <div class="timeline-entry__top">
                  <div class="d-flex flex-wrap align-center ga-2">
                    <span class="text-body-1 font-weight-medium">
                      {{ key.api_key_name || 'Unnamed key' }}
                    </span>
                    <v-chip size="small" variant="tonal" color="info" class="font-weight-medium">
                      <v-icon start size="16">mdi-download</v-icon>
                      {{ key.pulls }} pulls
                    </v-chip>
                    <v-chip size="small" variant="tonal" color="primary" class="font-weight-medium">
                      <v-icon start size="16">mdi-upload</v-icon>
                      {{ key.pushes }} pushes
                    </v-chip>
                  </div>
                  <div class="text-caption text-medium-emphasis text-no-wrap">
                    {{ key.pulls + key.pushes }} total
                  </div>
                </div>

                <div class="timeline-entry__meta mt-2">
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" color="success" class="mr-1">mdi-check-circle</v-icon>
                    <span>{{ key.success }} success</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" color="secondary" class="mr-1">mdi-pause-circle-outline</v-icon>
                    <span>{{ key.not_modified }} not modified</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" color="warning" class="mr-1">mdi-alert</v-icon>
                    <span>{{ key.conflicts }} conflicts</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" color="error" class="mr-1">mdi-close-circle</v-icon>
                    <span>{{ key.failures }} failures</span>
                  </div>
                </div>

                <div class="timeline-entry__meta mt-2">
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" class="mr-1">mdi-download</v-icon>
                    <span>{{ formatBytes(key.bytes_pulled) }} pulled</span>
                  </div>
                  <div class="timeline-entry__meta-item">
                    <v-icon size="14" class="mr-1">mdi-upload</v-icon>
                    <span>{{ formatBytes(key.bytes_pushed) }} pushed</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Per-key table -->
          <div v-else class="pa-3">
            <v-data-table
              :headers="keyStatsHeaders"
              :items="stats.by_key"
              :items-per-page="20"
              hide-default-footer
              density="compact"
              style="border-radius: 12px; overflow: hidden;"
              class="sync-history-table elevation-1"
            />
          </div>
        </v-window-item>
      </v-window>
    </v-card>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch } from 'vue';
import { useQuery } from '@tanstack/vue-query';
import { APIClient } from '@/api/APIClient';
import { SyncDirection, SyncHistoryResult, SyncHistoryEntry } from '@/types/SyncHistory';
import { simplifyDate, formatBytes } from '@/utils';

// View Mode: Default to timeline
const savedView = localStorage.getItem('syncViewMode');
const viewMode = ref<'timeline' | 'table'>(savedView === 'table' ? 'table' : 'timeline');

// Stats Tab
const statsTab = ref<'history' | 'by-key'>('history');

// Mobile Filter State
const showFiltersMobile = ref(false);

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

// Handle page change updates offset
function handlePageChange(val: number) {
  page.value = val;
}

function refetchAll() {
  refetchStats();
  refetchHistory();
}

function getResultColor(result: string) {
  switch (result) {
    case 'success': return 'success';
    case 'not_modified': return 'secondary';
    case 'conflict': return 'warning';
    case 'error': return 'error';
    case 'not_found': return 'grey';
    default: return 'default';
  }
}

function getResultIcon(result: string) {
  switch (result) {
    case 'success': return 'mdi-check-circle';
    case 'not_modified': return 'mdi-pause-circle-outline';
    case 'conflict': return 'mdi-alert';
    case 'error': return 'mdi-close-circle';
    case 'not_found': return 'mdi-file-search-outline';
    default: return 'mdi-help-circle-outline';
  }
}

function formatResultLabel(result: string) {
  switch (result) {
    case 'success': return 'Success';
    case 'not_modified': return 'Not modified';
    case 'conflict': return 'Conflict';
    case 'error': return 'Error';
    case 'not_found': return 'Not found';
    default: return result.replaceAll('_', ' ');
  }
}

function getStatusCodeColor(code: number) {
  if (code >= 500) return 'error';
  if (code >= 400) return 'warning';
  if (code >= 300) return 'secondary';
  if (code >= 200) return 'success';
  return 'default';
}

function truncate(str: string, n: number) {
  return (str.length > n) ? str.slice(0, n - 1) + '...' : str;
}

// Table headers for v-data-table
const tableHeaders = [
  { title: 'Time', key: 'created_at' },
  { title: 'Direction', key: 'direction' },
  { title: 'API Key', key: 'api_key_name' },
  { title: 'Result', key: 'result' },
  { title: 'Size', key: 'size_bytes' },
  { title: 'Duration', key: 'duration_ms' },
  { title: 'Device', key: 'device' },
  { title: 'Status', key: 'status_code' },
];

// Key stats headers for v-data-table
const keyStatsHeaders = [
  { title: 'API Key', key: 'api_key_name', sortable: false },
  { title: 'Pulls', key: 'pulls', align: 'end' as const, sortable: false },
  { title: 'Pushes', key: 'pushes', align: 'end' as const, sortable: false },
  { title: 'Success', key: 'success', align: 'end' as const, sortable: false },
  { title: 'Conflicts', key: 'conflicts', align: 'end' as const, sortable: false },
  { title: 'Failures', key: 'failures', align: 'end' as const, sortable: false },
];
</script>

<style scoped>
.gap-1 {
  gap: 4px;
}

.gap-2 {
  gap: 8px;
}

.sync-history-table :deep(.v-data-table__wrapper) {
  border-radius: 12px !important;
  overflow: hidden !important;
}

.timeline-entry {
  display: flex;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  background: rgba(var(--v-theme-surface-variant), 0.18);
  border-left: 4px solid rgb(var(--v-theme-secondary));
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}

.timeline-entry:hover {
  transform: translateX(2px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.12);
}

.timeline-entry--success {
  border-left-color: rgb(var(--v-theme-success));
}

.timeline-entry--not_modified {
  border-left-color: rgb(var(--v-theme-secondary));
}

.timeline-entry--conflict {
  border-left-color: rgb(var(--v-theme-warning));
}

.timeline-entry--error {
  border-left-color: rgb(var(--v-theme-error));
}

.timeline-entry--not_found {
  border-left-color: rgb(var(--v-theme-on-surface));
  opacity: 0.95;
}

.timeline-entry__rail {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 2px;
}

.timeline-entry__icon {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.timeline-entry__icon--pull {
  background: rgba(var(--v-theme-info), 0.18);
  color: rgb(var(--v-theme-info));
}

.timeline-entry__icon--push {
  background: rgba(var(--v-theme-primary), 0.18);
  color: rgb(var(--v-theme-primary));
}

.timeline-entry__icon--key {
  background: rgba(var(--v-theme-secondary), 0.18);
  color: rgb(var(--v-theme-secondary));
}

.key-timeline-entry {
  border-left-color: rgb(var(--v-theme-secondary));
}

.timeline-entry__body {
  flex: 1;
  min-width: 0;
}

.timeline-entry__top {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.timeline-entry__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 14px;
}

.timeline-entry__meta-item {
  display: inline-flex;
  align-items: center;
  font-size: 0.75rem;
  color: rgba(var(--v-theme-on-surface), 0.7);
  min-width: 0;
}

.timeline-entry__error {
  display: flex;
  align-items: flex-start;
  color: rgb(var(--v-theme-error));
  word-break: break-word;
}
</style>
