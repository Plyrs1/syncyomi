<template>
  <div class="d-inline-block">
    <v-dialog
      v-model="dialog"
      :fullscreen="!isDesktop"
      :scrim="true"
      transition="dialog-bottom-transition"
      persistent
      max-width="480px"
    >
      <template #activator="{ props }">
        <v-btn color="primary" variant="outlined" size="small" v-bind="props" class="text-none font-weight-medium px-4">
          Add API key
        </v-btn>
      </template>
      
      <v-card class="rounded-xl border border-opacity-12" elevation="4">
        <div v-if="!createdKey">
          <v-form
            ref="form"
            v-model="valid"
            @submit.prevent="handleSubmit"
          >
            <div class="d-flex align-center px-6 pt-5 pb-3">
              <div class="text-h6 font-weight-medium">New API key</div>
              <v-spacer></v-spacer>
              <v-btn icon="mdi-close" variant="text" density="comfortable" color="medium-emphasis" @click="closeDialog"></v-btn>
            </div>

            <v-card-text class="px-6 pb-2 pt-0">
              <div class="text-body-2 text-medium-emphasis mb-4">
                Create a new API key to authenticate Tachiyomi or other clients.
              </div>
              
              <v-text-field
                v-model="apiKey.name"
                :rules="[rules.required]"
                label="Name"
                variant="outlined"
                density="compact"
                placeholder="e.g. Phone, Tablet"
                autofocus
                hide-details="auto"
                class="mb-2"
              ></v-text-field>
            </v-card-text>
            
            <v-card-actions class="px-6 py-4">
              <v-spacer></v-spacer>
              <v-btn variant="text" color="medium-emphasis" class="text-none" @click="closeDialog">Cancel</v-btn>
              <v-btn type="submit" variant="flat" color="primary" class="text-none px-6 rounded-lg" :loading="isCreating">Create</v-btn>
            </v-card-actions>
          </v-form>
        </div>
        <div v-else>
          <div class="d-flex align-center px-6 pt-5 pb-3">
            <div class="text-h6 font-weight-medium text-success d-flex align-center">
              <v-icon color="success" class="mr-2" size="small">mdi-check-circle</v-icon>
              API key created
            </div>
            <v-spacer></v-spacer>
            <v-btn icon="mdi-close" variant="text" density="comfortable" color="medium-emphasis" @click="closeDialog"></v-btn>
          </div>
          
          <v-card-text class="px-6 pt-0 pb-6">
            <div class="text-body-2 text-medium-emphasis mb-4">
              Copy this key now. You can also reveal it later from the API keys list.
            </div>
            
            <div v-if="createdKey.name" class="mb-1 text-caption text-medium-emphasis font-weight-medium text-uppercase">
              {{ createdKey.name }}
            </div>
            
            <v-text-field
              :model-value="createdKey.key"
              readonly
              variant="outlined"
              density="compact"
              hide-details
              append-inner-icon="mdi-content-copy"
              @click:append-inner="copyToClipboard(createdKey.key)"
              class="api-key-field font-weight-medium"
            ></v-text-field>
          </v-card-text>
          <v-card-actions class="justify-end px-6 py-4">
            <v-btn color="primary" variant="flat" class="text-none px-6 rounded-lg" @click="closeDialog">Done</v-btn>
          </v-card-actions>
        </div>
      </v-card>
    </v-dialog>

    <!-- Feedback Snackbar -->
    <v-snackbar
      v-model="snackbarVisible"
      color="success"
      :timeout="2000"
      variant="elevated"
      location="bottom center"
    >
      {{ snackbarMessage }}
    </v-snackbar>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, Ref } from "vue";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { useDisplay } from "vuetify";


const dialog: Ref<boolean> = ref(false);
const valid = ref<boolean>(false);
const form = ref();
const { width } = useDisplay();
const queryClient = useQueryClient();
const apiKey = ref({
  name: "",
  scopes: [] as string[],
});
const createdKey = ref<APIKey | null>(null);

const snackbarVisible: Ref<boolean> = ref(false);
const snackbarMessage: Ref<string> = ref("");

const isDesktop = computed(() => {
  return width.value > 700;
});

const rules = {
  required: (value: string) => !!value || "Required.",
};

const closeDialog = () => {
  dialog.value = false;
  createdKey.value = null;
  apiKey.value = {
    name: "",
    scopes: [],
  };
  if (form.value) {
    form.value.reset();
  }
};

// create new api key
const createNewApiKey = useMutation({
  mutationFn: async (apikey: APIKey) => {
    return await APIClient.apikeys.create(apikey);
  },
  onSuccess: (data) => {
    createdKey.value = data;
    queryClient.invalidateQueries({queryKey: ["apiKeys"]});
  },
  onError: (error) => {
    console.log("createMutation error", error);
  },
});

const isCreating = computed(() => createNewApiKey.isPending.value);

const handleSubmit = () => {
  if (form.value.validate()) {
    if (apiKey.value.name === "") {
      return;
    }

    createNewApiKey.mutate(apiKey.value as unknown as APIKey);
  }
};

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text);
    snackbarMessage.value = "Copied to clipboard!";
    snackbarVisible.value = true;
  } catch (err) {
    snackbarMessage.value = "Error copying to clipboard!";
    snackbarVisible.value = true;
    console.error("Copy to clipboard failed:", err);
  }
};
</script>

<style scoped>
.api-key-field :deep(input) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace !important;
  font-size: 0.875rem !important;
  letter-spacing: 0.5px;
}
</style>
