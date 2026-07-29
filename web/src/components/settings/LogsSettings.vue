<template>
  <div>
    <div class="ops-panel-header">
      <h2 class="ops-panel-title">Log Configuration</h2>
    </div>

    <div v-if="isLoading" class="d-flex justify-center my-4">
      <v-progress-circular indeterminate color="primary"></v-progress-circular>
    </div>

    <div v-else-if="data">
      <!-- Group: Runtime Output -->
      <div class="ops-setting-group">
        <div class="ops-group-title">Runtime Output</div>
        <div class="ops-card">
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Log Level</span>
              <span class="ops-row-desc">Minimum severity level to write to disk and stdout. Debug is verbose.</span>
            </div>
            <div class="ops-input-select">
              <v-select
                :model-value="data.log_level"
                :items="LogLevelOptions"
                variant="outlined"
                density="compact"
                hide-details
                @update:model-value="setLogLevelUpdateMutation.mutate($event)"
              ></v-select>
            </div>
          </div>
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Log File Path</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.log_path || 'N/A' }}</span>
          </div>
        </div>
      </div>

      <!-- Group: Rotation Policy -->
      <div class="ops-setting-group">
        <div class="ops-group-title">Rotation Policy</div>
        <div class="ops-card">
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Max File Size</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.log_max_size }} MB</span>
          </div>
          <div class="ops-card-row">
            <div class="ops-row-info">
              <span class="ops-row-label">Max Backups</span>
            </div>
            <span class="ops-row-val-readonly">{{ data.log_max_backups }} files</span>
          </div>
        </div>
      </div>

      <!-- Group: Archived Logs -->
      <div class="ops-setting-group">
        <div class="ops-group-title">Archived Logs</div>
        <div class="ops-card">
          <table class="ops-simple-table">
            <thead>
              <tr>
                <th>Filename</th>
                <th>Size</th>
                <th>Last Modified</th>
                <th style="width: 50px;"></th>
              </tr>
            </thead>
            <tbody v-if="logFiles?.files && logFiles.files.length > 0">
              <tr v-for="item in logFiles.files" :key="item.filename">
                <td>{{ item.filename }}</td>
                <td>{{ item.size }}</td>
                <td>{{ simplifyDate(item.updated_at) }}</td>
                <td>
                  <v-btn icon="mdi-download" variant="text" density="comfortable" color="primary" @click="downloadLogFile(item.filename)"></v-btn>
                </td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr>
                <td colspan="4" class="text-center" style="padding: 2rem;">No log files found.</td>
              </tr>
            </tbody>
          </table>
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
import { Ref, ref, watch } from "vue";
import { LogLevelOptions } from "@/domain/constants";
import { baseUrl, simplifyDate } from "@/utils";

const snackbarVisible: Ref<boolean> = ref(false);
const snackbarMessage: Ref<string> = ref("Config updated successfully!");
const snackbarColor: Ref<string> = ref("success");

// Get QueryClient from context
const queryClient = useQueryClient();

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
      console.error("Error fetching config", isError.value);
      snackbarMessage.value = "Error fetching config!";
      snackbarColor.value = "error";
      snackbarVisible.value = true;
    }
  },
);

const { data: logFiles } = useQuery({
  queryKey: ["log-files"],
  queryFn: () => APIClient.logs.files(),
  retry: false,
  refetchOnWindowFocus: false,
});

watch(
  () => isError,
  (newVal) => {
    if (newVal && isError.value) {
      console.error("Error fetching log-files", isError.value);
      snackbarMessage.value = "Error fetching log-files!";
      snackbarColor.value = "error";
      snackbarVisible.value = true;
    }
  },
);

const setLogLevelUpdateMutation = useMutation({
  mutationFn: (val: string) =>
    APIClient.config.update({
      log_level: val,
    }),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ["config"] });
    snackbarMessage.value = "Log level updated successfully!";
    snackbarColor.value = "success";
    snackbarVisible.value = true;
  },
  onError: () => {
    snackbarVisible.value = true;
    snackbarColor.value = "error";
    snackbarMessage.value = "Error updating config!";
  },
});

const downloadLogFile = async (filename: string) => {
  try {
    const response = await fetch(`${baseUrl()}api/logs/files/${filename}`);
    const blob = await response.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    link.click();
    URL.revokeObjectURL(url);
  } catch (error) {
    console.error("Error downloading log file:", error);
    snackbarVisible.value = true;
    snackbarColor.value = "error";
    snackbarMessage.value = "Error downloading log file!";
  }
};
</script>
