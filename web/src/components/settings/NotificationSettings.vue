<template>
  <div>
    <div class="ops-panel-header">
      <h2 class="ops-panel-title">Notifications</h2>
      <AddNotification />
    </div>

    <div v-if="isLoading" class="d-flex justify-center my-4">
      <v-progress-circular indeterminate color="primary"></v-progress-circular>
    </div>

    <div v-else-if="dataTableComputed.length === 0" class="ops-empty-state">
      <v-icon size="64" color="rgba(var(--v-theme-on-surface), 0.3)">mdi-bell-off-outline</v-icon>
      <div>
        <h3 class="mb-2" style="color: rgb(var(--v-theme-on-surface));">No channels configured</h3>
        <p>Set up notifications to get alerts for SyncYomi events.</p>
      </div>
    </div>

    <div v-else>
      <div v-for="item in dataTableComputed" :key="item.id" class="ops-item-card">
        <div class="ops-item-main">
          <div class="ops-item-name">
            <v-switch
              v-model="item.enabled"
              color="primary"
              hide-details
              density="compact"
              readonly
              class="mr-2"
              style="flex: none;"
            ></v-switch>
            {{ item.name }}
            <span v-if="!item.enabled" class="text-caption ml-2" style="color: rgba(var(--v-theme-on-surface), 0.5);">(Disabled)</span>
          </div>
          <div class="ops-item-meta">
            <span class="ops-badge" style="background-color: rgba(var(--v-theme-on-surface), 0.1); color: rgba(var(--v-theme-on-surface), 0.8);">
              {{ item.type }}
            </span>
            <span>Events: {{ item.events ? item.events.length : 0 }}</span>
          </div>
        </div>
        <div class="ops-actions-group d-flex gap-2">
          <!-- Edit button would go here, omitting as it's not implemented in original -->
          <v-btn
            icon="mdi-delete"
            variant="text"
            color="error"
            density="comfortable"
            @click="showDeleteConfirmation(item.id)"
          ></v-btn>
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

    <confirmation-modal
      ref="deleteConfirmationModal"
      title="Delete Notification"
      message="Are you sure you want to delete this notification?"
      @confirmed="confirmedDeleteNotification"
      @canceled="canceledDeleteNotification"
    />
  </div>
</template>

<script lang="ts" setup>
import { APIClient } from "@/api/APIClient";
import { computed, Ref, ref, watch } from "vue";
import AddNotification from "@/components/modals/AddNotification.vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Notification } from "@/types/Notification";
import ConfirmationModal from "@/components/modals/DeleteConfirmationModal.vue";

const snackbarVisible: Ref<boolean> = ref(false);
const snackbarMessage: Ref<string> = ref("");
const snackbarColor: Ref<string> = ref("success");
const deleteConfirmationModal = ref<InstanceType<typeof ConfirmationModal> | null>(null);
const selectedNotificationId: Ref<number> = ref(0);

// Get QueryClient from context
const queryClient = useQueryClient();

const { isLoading, data, refetch, isError } = useQuery({
  queryKey: ["notifications"],
  queryFn: () => APIClient.notifications.getAll(),
  retry: false,
  refetchOnWindowFocus: false,
});

watch(
  () => isError,
  (newVal) => {
    if (newVal && isError.value) {
      console.error("Error fetching notifications", isError.value);
      snackbarMessage.value = "Error fetching notifications!";
      snackbarColor.value = "error";
      snackbarVisible.value = true;
    }
  },
);

const deleteNotification = useMutation({
  mutationFn: (id: number) => APIClient.notifications.delete(id),
  onSuccess: () => {
    snackbarVisible.value = true;
    snackbarMessage.value = "Notification deleted successfully!";
    snackbarColor.value = "success";
    queryClient.invalidateQueries({ queryKey: ["notifications"] });
    refetch();
  },
  onError: (error) => {
    console.log(error);
    snackbarVisible.value = true;
    snackbarMessage.value = "Error deleting notification!";
    snackbarColor.value = "error";
  },
});

const showDeleteConfirmation = (id: number) => {
  selectedNotificationId.value = id;
  deleteConfirmationModal.value?.showModal();
};

const confirmedDeleteNotification = () => {
  deleteNotification.mutate(selectedNotificationId.value);
};

const canceledDeleteNotification = () => {
  selectedNotificationId.value = 0;
};

const dataTableComputed = computed(() => {
  if (data.value && data.value.length > 0) {
    return data.value.map((item: Notification) => ({
      id: item.id,
      enabled: item.enabled,
      name: item.name,
      type: item.type,
      events: item.events,
    }));
  } else {
    return [];
  }
});
</script>
