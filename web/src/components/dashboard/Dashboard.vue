<template>
  <div>
    <v-row class="mb-4 align-center">
      <v-col>
        <h1 class="text-h4">Sync history</h1>
      </v-col>
      <v-col class="d-flex justify-end align-center gap-4">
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
          class="mr-2"
          style="max-width: 150px"
        ></v-select>
        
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
          class="mr-2"
          style="max-width: 150px"
        ></v-select>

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
          class="mr-2"
          style="max-width: 150px"
        ></v-select>

        <v-text-field
          v-model="filters.api_key_name"
          placeholder="Filter by API key"
          density="compact"
          hide-details
          variant="outlined"
          class="mr-2"
          style="max-width: 200px"
          clearable
        ></v-text-field>

        <v-btn icon="mdi-refresh" variant="text" @click="refetchAll"></v-btn>
      </v-col>
    </v-row>

    <v-row class="mb-6">
      <v-col cols="12" sm="6" md="2">
        <v-card variant="tonal" color="info">
          <v-card-text class="text-center">
            <div class="text-overline">Pulls</div>
            <div class="text-h4">{{ stats?.total_pulls || 0 }}</div>
            <div class="text-caption mt-1">{{ formatBytes(stats?.bytes_pulled || 0) }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" sm="6" md="2">
        <v-card variant="tonal" color="primary">
          <v-card-text class="text-center">
            <div class="text-overline">Pushes</div>
            <div class="text-h4">{{ stats?.total_pushes || 0 }}</div>
            <div class="text-caption mt-1">{{ formatBytes(stats?.bytes_pushed || 0) }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" sm="6" md="2">
        <v-card variant="tonal" color="success">
          <v-card-text class="text-center">
            <div class="text-overline">Success</div>
            <div class="text-h4">{{ stats?.success || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" sm="6" md="2">
        <v-card variant="tonal" color="secondary">
          <v-card-text class="text-center">
            <div class="text-overline">Not Modified</div>
            <div class="text-h4">{{ stats?.not_modified || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" sm="6" md="2">
        <v-card variant="tonal" color="warning">
          <v-card-text class="text-center">
            <div class="text-overline">Conflicts</div>
            <div class="text-h4">{{ stats?.conflicts || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" sm="6" md="2">
        <v-card variant="tonal" color="error">
          <v-card-text class="text-center">
            <div class="text-overline">Failures</div>
            <div class="text-h4">{{ stats?.failures || 0 }}</div>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>

    <v-card class="mb-6" v-if="stats?.by_key?.length" variant="outlined">
      <v-card-title>Activity by API Key</v-card-title>
      <v-table density="compact">
        <thead>
          <tr>
            <th>Key</th>
            <th class="text-right">Pulls</th>
            <th class="text-right">Pushes</th>
            <th class="text-right">Success</th>
            <th class="text-right">Conflicts</th>
            <th class="text-right">Failures</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="key in stats.by_key" :key="key.api_key_name">
            <td>{{ key.api_key_name }}</td>
            <td class="text-right">{{ key.pulls }}</td>
            <td class="text-right">{{ key.pushes }}</td>
            <td class="text-right">{{ key.success }}</td>
            <td class="text-right">{{ key.conflicts }}</td>
            <td class="text-right">{{ key.failures }}</td>
          </tr>
        </tbody>
      </v-table>
    </v-card>

    <v-card variant="outlined">
      <v-table hover>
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
          <tr v-for="item in history?.items" :key="item.id">
            <td class="text-no-wrap">{{ simplifyDate(item.created_at) }}</td>
            <td>
              <v-chip
                :color="item.direction === 'pull' ? 'info' : 'primary'"
                size="small"
                variant="flat"
                class="text-uppercase"
              >
                {{ item.direction }}
              </v-chip>
            </td>
            <td>{{ item.api_key_name }}</td>
            <td>
              <v-chip
                :color="getResultColor(item.result)"
                size="small"
                variant="tonal"
              >
                {{ item.result.replace('_', ' ') }}
              </v-chip>
            </td>
            <td class="text-no-wrap">{{ formatBytes(item.size_bytes) }}</td>
            <td>{{ item.duration_ms }}ms</td>
            <td>
              <div v-if="item.device_name">{{ item.device_name }}</div>
              <div class="text-caption text-medium-emphasis" v-if="!item.device_name && item.user_agent" :title="item.user_agent">
                {{ truncate(item.user_agent, 20) }}
              </div>
            </td>
            <td>{{ item.status_code }}</td>
          </tr>
          <tr v-if="!history?.items?.length && !historyLoading">
            <td colspan="8" class="text-center pa-4 text-medium-emphasis">
              No sync history found for this period.
            </td>
          </tr>
          <tr v-if="historyLoading">
            <td colspan="8" class="text-center pa-4">
              <v-progress-circular indeterminate color="primary"></v-progress-circular>
            </td>
          </tr>
        </tbody>
      </v-table>
      
      <v-divider></v-divider>
      
      <div class="pa-4 d-flex align-center justify-space-between" v-if="history?.total">
        <div class="text-body-2 text-medium-emphasis">
          Showing {{ pageOffset + 1 }} to {{ Math.min(pageOffset + limit, history.total) }} of {{ history.total }} entries
        </div>
        <v-pagination
          v-model="page"
          :length="Math.ceil(history.total / limit)"
          :total-visible="5"
          density="comfortable"
        ></v-pagination>
      </div>
    </v-card>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch } from 'vue';
import { useQuery } from '@tanstack/vue-query';
import { APIClient } from '@/api/APIClient';
import { SyncDirection, SyncHistoryResult } from '@/types/SyncHistory';
import { simplifyDate, formatBytes } from '@/utils';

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
    default: return 'default';
  }
}

function truncate(str: string, n: number) {
  return (str.length > n) ? str.slice(0, n - 1) + '...' : str;
}
</script>

<style scoped>
.gap-4 {
  gap: 16px;
}
</style>