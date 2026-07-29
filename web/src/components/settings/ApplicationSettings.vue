<template>
  <div>
    <div class="ops-panel-header">
      <h2 class="ops-panel-title">Application</h2>
    </div>
    
    <div v-if="isLoading" class="d-flex justify-center my-4">
      <v-progress-circular indeterminate color="primary"></v-progress-circular>
    </div>
    
    <div v-else-if="data">
      <!-- Group: Server Details -->
      <div class="ops-setting-group">
        <div class="ops-group-title">Server Details</div>
        <div class="ops-card">
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Base URL</span>
              <span class="ops-row-desc">The primary URL where SyncYomi is accessible. Set via config.toml and restart to take effect.</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.base_url || 'N/A' }}</span>
          </div>
          
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Host</span>
              <span class="ops-row-desc">Server binding address.</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.host || 'N/A' }}</span>
          </div>

          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Port</span>
              <span class="ops-row-desc">Server listening port.</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.port || 'N/A' }}</span>
          </div>
        </div>
      </div>

      <!-- Group: System Build -->
      <div class="ops-setting-group">
        <div class="ops-group-title">System Build</div>
        <div class="ops-card">
          <div v-if="updateData && updateData.html_url" class="ops-card-row" style="background-color: rgba(92, 187, 246, 0.05);">
            <div class="ops-row-info">
              <span class="ops-row-label">Update Available</span>
              <span class="ops-row-desc">Version {{ updateData.name }} is available. Pull latest docker image to update.</span>
            </div>
            <a :href="updateData.html_url" target="_blank" rel="noopener noreferrer" style="text-decoration: none;">
              <span class="ops-badge" style="background-color: rgb(var(--v-theme-primary)); color: rgb(var(--v-theme-on-primary)); cursor: pointer;">
                View
              </span>
            </a>
          </div>
          
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Current Version</span>
            </div>
            <span class="ops-row-val-readonly" :style="data.version === 'dev' ? 'color: rgb(var(--v-theme-warning))' : ''">
              {{ data.version || 'dev' }}
            </span>
          </div>
          
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Commit</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.commit || 'dev' }}</span>
          </div>
          
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Build Date</span>
            </div>
            <span class="ops-row-val-readonly">{{ simplifyDate(data.date || '') || 'dev' }}</span>
          </div>
        </div>
      </div>

      <!-- Group: Preferences -->
      <div class="ops-setting-group">
        <div class="ops-group-title">Preferences</div>
        <div class="ops-card">
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Check for Updates</span>
              <span class="ops-row-desc">Automatically check GitHub for new releases.</span>
            </div>
            <v-switch
              :model-value="data.check_for_updates"
              color="primary"
              hide-details
              density="compact"
              @change="toggleCheckUpdateMutation.mutate($event.target.checked)"
            ></v-switch>
          </div>
          
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">History Retention</span>
              <span class="ops-row-desc">How long to keep sync history. 0 means keep forever.</span>
            </div>
            <div class="ops-input-select">
              <v-select
                :model-value="data.sync_history_retention_days"
                :items="[
                  { title: 'Forever', value: 0 },
                  { title: '7 days', value: 7 },
                  { title: '30 days', value: 30 },
                  { title: '90 days', value: 90 }
                ]"
                hide-details
                variant="outlined"
                density="compact"
                @update:model-value="updateRetentionMutation.mutate($event)"
              ></v-select>
            </div>
          </div>
          
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Theme</span>
              <span class="ops-row-desc">Follow system, or force dark/light.</span>
            </div>
            <div class="ops-input-select">
              <v-select
                v-model="themeSelection"
                :items="[
                  { title: 'Dark', value: 'dark' },
                  { title: 'Light', value: 'light' },
                  { title: 'Auto', value: 'auto' }
                ]"
                hide-details
                variant="outlined"
                density="compact"
              ></v-select>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Feedback Snackbar -->
    <v-snackbar
      v-model="snackbarVisible"
      :color="snackbarColor"
      :timeout="3000"
      variant="elevated"
    >
      {{ snackbarMessage }}
    </v-snackbar>
  </div>
</template>

<script lang="ts" setup>
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { computed, Ref, ref, watch, onMounted, onUnmounted } from "vue";
import { useTheme } from "vuetify";
import { simplifyDate } from "@/utils";

const snackbarVisible: Ref<boolean> = ref(false);
const snackbarMessage: Ref<string> = ref("Config updated successfully!");
const snackbarColor: Ref<string> = ref("success");
const theme = useTheme();

// Get QueryClient from context
const queryClient = useQueryClient();

const localStoredTheme = localStorage.getItem("theme");
const themeSelection = ref(localStoredTheme || 'dark');

const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");

const handleSystemThemeChange = () => {
  if (themeSelection.value === "auto") {
    theme.global.name.value = mediaQuery.matches ? "dark" : "light";
  }
};

watch(themeSelection, (newValue) => {
  if (newValue === 'dark') {
    theme.global.name.value = "dark";
    localStorage.setItem("theme", "dark");
  } else if (newValue === 'light') {
    theme.global.name.value = "light";
    localStorage.setItem("theme", "light");
  } else if (newValue === 'auto') {
    theme.global.name.value = mediaQuery.matches ? "dark" : "light";
    localStorage.setItem("theme", "auto");
  }
});

onMounted(() => {
  mediaQuery.addEventListener("change", handleSystemThemeChange);
});

onUnmounted(() => {
  mediaQuery.removeEventListener("change", handleSystemThemeChange);
});

const { isLoading, data, isError } = useQuery({
  queryKey: ["config"],
  queryFn: () => APIClient.config.get(),
  retry: false,
  refetchOnWindowFocus: false,
});

watch(
  () => isError,
  (newVal) => {
    if (newVal && isError.value) {
      console.error("Error fetching Config ", isError.value);
      snackbarMessage.value = "Error fetching Config";
      snackbarColor.value = "error";
      snackbarVisible.value = true;
    }
  },
);

const toggleCheckUpdateMutation = useMutation({
  mutationFn: (val: boolean) =>
    APIClient.config.update({
      check_for_updates: val,
    }),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ["config"] });
    checkUpdateMutation.mutate();
    snackbarMessage.value = "Config updated successfully!";
    snackbarColor.value = "success";
    snackbarVisible.value = true;
  },
  onError: () => {
    snackbarVisible.value = true;
    snackbarColor.value = "error";
    snackbarMessage.value = "Error updating config!";
  },
});

const updateRetentionMutation = useMutation({
  mutationFn: (val: number) =>
    APIClient.config.update({
      sync_history_retention_days: val,
    }),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ["config"] });
    snackbarMessage.value = "Retention updated successfully!";
    snackbarColor.value = "success";
    snackbarVisible.value = true;
  },
  onError: () => {
    snackbarVisible.value = true;
    snackbarColor.value = "error";
    snackbarMessage.value = "Error updating config!";
  },
});

const { data: updateData, isError: updateError } = useQuery({
  queryKey: ["updates"],
  queryFn: () => APIClient.updates.getLatestRelease(),
  retry: false,
  refetchOnWindowFocus: false,
});

watch(
  () => updateError,
  (newVal) => {
    if (newVal && updateError.value) {
      console.error("Error fetching updates ", updateError.value);
      snackbarMessage.value = "Error fetching updates";
      snackbarColor.value = "error";
      snackbarVisible.value = true;
    }
  },
);

const checkUpdateMutation = useMutation({
  mutationFn: () => APIClient.updates.check(),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ["updates"] });
  },
  onError: (error) => {
    console.log(error);
  },
});
</script>
