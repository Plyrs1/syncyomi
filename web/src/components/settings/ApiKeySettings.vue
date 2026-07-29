<template>
  <div>
    <div class="ops-panel-header">
      <h2 class="ops-panel-title">API Keys</h2>
      <AddApiKey />
    </div>

    <div v-if="isLoading" class="d-flex justify-center my-4">
      <v-progress-circular indeterminate color="primary"></v-progress-circular>
    </div>

    <div v-else-if="dataTableComputed.length === 0" class="ops-empty-state">
      <v-icon size="64" color="rgba(var(--v-theme-on-surface), 0.3)">mdi-key-outline</v-icon>
      <div>
        <h3 class="mb-2" style="color: rgb(var(--v-theme-on-surface));">No API keys found</h3>
        <p>Generate a key to authenticate external clients with SyncYomi.</p>
      </div>
    </div>

    <div v-else>
      <div v-for="item in dataTableComputed" :key="item.key" class="ops-item-card">
        <div class="ops-item-main">
          <div class="ops-item-name">{{ item.name }}</div>
          <div class="ops-item-meta">
            <span class="ops-masked-key">
              {{ showPassword[item.key] ? item.key : 'sym_••••••••••••••••' }}
            </span>
            <span v-if="item.created_at" class="text-caption">
              Created: {{ simplifyDate(item.created_at) }}
            </span>
          </div>
        </div>
        <div class="ops-actions-group d-flex gap-2">
          <v-btn
            :icon="showPassword[item.key] ? 'mdi-eye-off' : 'mdi-eye'"
            variant="text"
            density="comfortable"
            color="medium-emphasis"
            @click="togglePasswordVisibility(item.key)"
          ></v-btn>
          <v-btn
            icon="mdi-content-copy"
            variant="text"
            density="comfortable"
            color="medium-emphasis"
            @click="copyToClipboard(item.key)"
          ></v-btn>
          <v-btn
            icon="mdi-qrcode"
            variant="text"
            density="comfortable"
            color="medium-emphasis"
            @click="showQrCode(item.key)"
          ></v-btn>
          <v-btn
            icon="mdi-delete"
            variant="text"
            density="comfortable"
            color="error"
            @click="showDeleteConfirmation(item.name)"
          ></v-btn>
        </div>
      </div>
    </div>

    <!-- Feedback Snackbar -->
    <v-snackbar
      v-model="snackbarVisible"
      :color="snackbarColor"
      :timeout="1500"
      variant="elevated"
    >
      {{ snackbarMessage }}
    </v-snackbar>

    <qr-code-modal ref="qrCodeModal" />

    <confirmation-modal
      ref="deleteConfirmationModal"
      title="Delete API Key"
      message="Are you sure you want to delete this API key? Any clients using it will be disconnected."
      @confirmed="confirmedDeleteNotification"
      @canceled="canceledDeleteNotification"
    />
  </div>
</template>

<script lang="ts" setup>
import { APIClient } from "@/api/APIClient";
import { computed, reactive, Ref, ref, watch } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import ConfirmationModal from "@/components/modals/DeleteConfirmationModal.vue";
import QrCodeModal from "@/components/modals/ShowQRCode.vue";
import AddApiKey from "@/components/modals/AddApiKey.vue";
import { simplifyDate } from "@/utils";

interface ShowPassword {
  [key: string]: boolean;
}

const snackbarVisible: Ref<boolean> = ref(false);
const snackbarMessage: Ref<string> = ref("");
const snackbarColor: Ref<string> = ref("success");
const qrCodeModal = ref<InstanceType<typeof QrCodeModal> | null>(null);
const deleteConfirmationModal = ref<InstanceType<typeof ConfirmationModal> | null>(null);
const selectedApiKey: Ref<string> = ref("");
const showPassword: ShowPassword = reactive({});

// Get QueryClient from context
const queryClient = useQueryClient();

const { isLoading, isError, data } = useQuery({
  queryKey: ["apiKeys"],
  queryFn: () => APIClient.apikeys.getAll(),
  retry: false,
  refetchOnWindowFocus: false,
});

watch(
  () => isError,
  (newVal) => {
    if (newVal && isError.value) {
      console.error("Error fetching API Keys:", isError.value);
      snackbarMessage.value = "Error fetching API Keys!";
      snackbarColor.value = "error";
      snackbarVisible.value = true;
    }
  },
);

const deleteApiKey = useMutation({
  mutationFn: (name: string) => APIClient.apikeys.delete(name),
  onSuccess: () => {
    snackbarVisible.value = true;
    snackbarMessage.value = "Api Key deleted successfully!";
    snackbarColor.value = "success";
    queryClient.invalidateQueries({ queryKey: ["apiKeys"] });
  },
  onError: (error) => {
    console.log(error);
    snackbarVisible.value = true;
    snackbarMessage.value = "Error deleting Api Key!";
    snackbarColor.value = "error";
  },
});

const togglePasswordVisibility = (key: string) => {
  showPassword[key] = !showPassword[key];
};

const showDeleteConfirmation = (name: string) => {
  selectedApiKey.value = name;
  deleteConfirmationModal.value?.showModal();
};

const confirmedDeleteNotification = () => {
  deleteApiKey.mutate(selectedApiKey.value);
};

const canceledDeleteNotification = () => {
  selectedApiKey.value = "";
};

const showQrCode = (key: string) => {
  qrCodeModal.value?.showModal(key);
};

const dataTableComputed = computed(() => {
  if (data.value && data.value.length > 0) {
    return data.value.map((item: APIKey) => ({
      name: item.name,
      key: item.key,
      created_at: item.created_at,
    }));
  } else {
    return [];
  }
});

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text);
    snackbarVisible.value = true;
    snackbarMessage.value = "Copied to clipboard!";
    snackbarColor.value = "success";
  } catch (err) {
    snackbarVisible.value = true;
    snackbarMessage.value = "Error copying to clipboard!";
    snackbarColor.value = "error";
    console.error("Copy to clipboard failed:", err);
  }
};
</script>
