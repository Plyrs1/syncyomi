<template>
  <div class="d-inline-block">
    <v-dialog
      v-model="dialog"
      :fullscreen="!isDesktop"
      :scrim="true"
      transition="dialog-bottom-transition"
      max-width="600px"
    >
      <template #activator="{ props }">
        <v-btn color="primary" variant="outlined" size="small" v-bind="props" class="text-none font-weight-medium px-4">
          Add notification
        </v-btn>
      </template>
      <v-card class="rounded-xl border border-opacity-12" elevation="4">
        <v-form ref="form" v-model="valid" @submit.prevent="submit()">
          <div class="d-flex align-center px-6 pt-5 pb-3">
            <div class="text-h6 font-weight-medium">New notification</div>
            <v-spacer></v-spacer>
            <v-btn icon="mdi-close" variant="text" density="comfortable" color="medium-emphasis" @click="dialog = false"></v-btn>
          </div>

          <v-card-text class="px-6 py-0">
            <!-- Basics Section -->
            <div class="text-subtitle-2 font-weight-medium text-medium-emphasis text-uppercase tracking-wide mb-3 mt-2">Basics</div>
            <v-row dense>
              <v-col cols="12" sm="6">
                <v-text-field
                  v-model="initialValuesRef.name"
                  :rules="[rules.required]"
                  label="Name"
                  variant="outlined"
                  density="compact"
                  placeholder="e.g. My Discord"
                  hide-details="auto"
                ></v-text-field>
              </v-col>
              <v-col cols="12" sm="6">
                <v-select
                  v-model="initialValuesRef.type"
                  :items="NotificationTypeOptions"
                  label="Provider"
                  variant="outlined"
                  density="compact"
                  clearable
                  hide-details="auto"
                ></v-select>
              </v-col>
            </v-row>

            <!-- Events Section -->
            <div class="text-subtitle-2 font-weight-medium text-medium-emphasis text-uppercase tracking-wide mb-3 mt-6">Events</div>
            <v-card variant="outlined" class="mb-4 rounded-lg border-opacity-25 event-list-card">
              <v-list density="compact" bg-color="transparent" class="py-0 event-list">
                <template v-for="(event, index) in EventOptions" :key="event.title">
                  <v-list-item class="px-4 py-2">
                    <template #prepend>
                      <v-checkbox-btn v-model="eventStates[event.value]" color="primary" density="compact" class="mr-3"></v-checkbox-btn>
                    </template>
                    <v-list-item-title class="font-weight-medium text-body-2 event-title">{{ event.title }}</v-list-item-title>
                    <v-list-item-subtitle class="text-caption event-subtitle">{{ event.subtitle }}</v-list-item-subtitle>
                  </v-list-item>
                  <v-divider v-if="index < EventOptions.length - 1" class="border-opacity-12"></v-divider>
                </template>
              </v-list>
            </v-card>

            <!-- Provider Settings Section -->
            <template v-if="initialValuesRef.type">
              <div class="text-subtitle-2 font-weight-medium text-medium-emphasis text-uppercase tracking-wide mb-3 mt-6">Configuration</div>
              
              <!-- Discord -->
              <div v-if="initialValuesRef.type === 'DISCORD'" class="mb-4">
                <div class="text-caption text-medium-emphasis mb-3">
                  Create a <a class="text-primary font-weight-medium text-decoration-none" href="https://support.discord.com/hc/en-us/articles/228383668-Intro-to-Webhooks" target="_blank">webhook</a> in your Discord server and paste the URL below.
                </div>
                <v-text-field
                  v-model="initialValuesRef.webhook"
                  :rules="[rules.required]"
                  label="Webhook URL"
                  variant="outlined"
                  density="compact"
                  placeholder="https://discord.com/api/webhooks/..."
                  :type="showPassword ? 'text' : 'password'"
                  :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
                  @click:append-inner="showPassword = !showPassword"
                  hide-details="auto"
                ></v-text-field>
              </div>

              <!-- Notifiarr -->
              <div v-if="initialValuesRef.type === 'NOTIFIARR'" class="mb-4">
                <div class="text-caption text-medium-emphasis mb-3">
                  Enable the syncyomi integration in Notifiarr and optionally create a new API Key.
                </div>
                <v-text-field
                  v-model="initialValuesRef.api_key"
                  :rules="[rules.required]"
                  label="API Key"
                  variant="outlined"
                  density="compact"
                  :type="showPassword ? 'text' : 'password'"
                  :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
                  @click:append-inner="showPassword = !showPassword"
                  hide-details="auto"
                ></v-text-field>
              </div>

              <!-- Telegram -->
              <div v-if="initialValuesRef.type === 'TELEGRAM'" class="mb-4">
                <div class="text-caption text-medium-emphasis mb-3">
                  Create a bot via BotFather. Read <a class="text-primary font-weight-medium text-decoration-none" href="https://core.telegram.org/bots#3-how-do-i-create-a-bot" rel="noopener noreferrer" target="_blank">how to create a bot</a>.
                </div>
                <v-text-field
                  v-model="initialValuesRef.token"
                  :rules="[rules.required]"
                  label="Bot Token"
                  variant="outlined"
                  density="compact"
                  placeholder="1234567890:ABCDEDefacer1234567890abcdef1234567890"
                  :type="showPassword ? 'text' : 'password'"
                  :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
                  @click:append-inner="showPassword = !showPassword"
                  hide-details="auto"
                  class="mb-3"
                ></v-text-field>

                <v-text-field
                  v-model="initialValuesRef.channel"
                  :rules="[rules.required]"
                  label="Chat/Channel ID"
                  variant="outlined"
                  density="compact"
                  placeholder="-1001234567890"
                  hide-details="auto"
                ></v-text-field>
              </div>

              <!-- ntfy -->
              <div v-if="initialValuesRef.type === 'NTFY'" class="mb-4">
                <div class="text-caption text-medium-emphasis mb-3">
                  Link to a topic on your server or public ntfy. Learn more at <a class="text-primary font-weight-medium text-decoration-none" href="https://ntfy.sh" target="_blank">ntfy.sh</a>.
                </div>
                <v-text-field
                  v-model="initialValuesRef.webhook"
                  :rules="[rules.required]"
                  label="Topic URL"
                  variant="outlined"
                  density="compact"
                  placeholder="https://ntfy.sh/my_secret_topic"
                  :type="showPassword ? 'text' : 'password'"
                  :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
                  @click:append-inner="showPassword = !showPassword"
                  hide-details="auto"
                ></v-text-field>
              </div>
            </template>
            <div v-else class="text-caption text-medium-emphasis text-center py-4 my-2 border rounded-lg border-dashed">
              Select a provider above to configure settings
            </div>
          </v-card-text>

          <v-card-actions class="px-6 py-4 bg-surface-light border-t border-opacity-12">
            <v-btn
              :disabled="isTestButtonDisabled"
              variant="tonal"
              color="medium-emphasis"
              class="text-none px-4 rounded-lg"
              @click="testNotification"
              :loading="isTesting"
            >
              Test
            </v-btn>
            <v-spacer></v-spacer>
            <v-btn variant="text" color="medium-emphasis" class="text-none" @click="dialog = false">Cancel</v-btn>
            <v-btn type="submit" variant="flat" color="primary" class="text-none px-6 rounded-lg" :loading="isSaving">Save</v-btn>
          </v-card-actions>
        </v-form>
      </v-card>
    </v-dialog>
    
    <!-- Test result snackbar -->
    <v-snackbar
      v-model="testSnackbar.show"
      :color="testSnackbar.color"
      :timeout="3000"
      variant="elevated"
      location="bottom center"
    >
      {{ testSnackbar.text }}
    </v-snackbar>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, Ref } from "vue";
import {
  EventOptions as RawEventOptions,
  NotificationTypeOptions,
} from "@/domain/constants";
import {
  Notification,
  NotificationEvent,
  NotificationType,
} from "@/types/Notification";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { useDisplay } from "vuetify";

interface InitialValues {
  id: number;
  enabled: boolean;
  type: NotificationType;
  name: string;
  webhook?: string;
  token?: string;
  api_key?: string;
  channel?: string;
  events: NotificationEvent[];
  eventStates: Record<string, boolean>;
}

const dialog: Ref<boolean> = ref(false);
const valid = ref<boolean>(false);
const showPassword: Ref<boolean> = ref(false);
const form = ref();
const { width } = useDisplay();
const queryClient = useQueryClient();

const testSnackbar = ref({
  show: false,
  text: "",
  color: "success"
});

const EventOptions = RawEventOptions.map((event) => ({
  ...event,
  enabled: false,
}));

const eventStates: Ref<Record<string, boolean>> = ref(
  Object.fromEntries(
    EventOptions.map((event) => [event.value, false])
  ) as Record<string, boolean>
);

const isDesktop = computed(() => {
  return width.value > 700;
});

const initialValuesRef: Ref<InitialValues> = ref({
  id: 0,
  enabled: false,
  type: "" as NotificationType,
  name: "",
  webhook: "",
  token: "",
  api_key: "",
  channel: "",
  events: [],
  eventStates: {},
});

const rules = {
  required: (value: string) => !!value || "Required.",
};

const resetSelectedNotifications = () => {
  initialValuesRef.value.type = "" as NotificationType;
  Object.keys(eventStates.value).forEach((key) => {
    eventStates.value[key] = false;
  });
};

// create new notification
const createNotificationMutation = useMutation({
  mutationFn: async (values: Notification) => {
    await APIClient.notifications.create(values);
  },
  onSuccess: () => {
    dialog.value = false;
    form.value.reset();
    resetSelectedNotifications();
    queryClient.invalidateQueries({queryKey: ["notifications"]});
  },
  onError: (error) => {
    console.log("createMutation error", error);
  },
});

// test notification
const testNotificationMutation = useMutation({
  mutationFn: async (values: Notification) => {
    await APIClient.notifications.test(values);
  },
  onSuccess: () => {
    testSnackbar.value = {
      show: true,
      text: "Test notification sent successfully",
      color: "success"
    };
  },
  onError: (error) => {
    console.log("testMutation error", error);
    testSnackbar.value = {
      show: true,
      text: "Failed to send test notification",
      color: "error"
    };
  },
});

const isTesting = computed(() => testNotificationMutation.isPending.value);
const isSaving = computed(() => createNotificationMutation.isPending.value);

// Disable test button if required fields are not filled
const isTestButtonDisabled = computed(() => {
  if (!initialValuesRef.value.type) {
    return true;
  }
  if (
    initialValuesRef.value.type === "DISCORD" &&
    (!initialValuesRef.value.webhook || initialValuesRef.value.webhook === "")
  ) {
    return true;
  }
  if (
    initialValuesRef.value.type === "NOTIFIARR" &&
    (!initialValuesRef.value.api_key || initialValuesRef.value.api_key === "")
  ) {
    return true;
  }
  if (
    initialValuesRef.value.type === "TELEGRAM" &&
    (!initialValuesRef.value.token ||
      initialValuesRef.value.token === "" ||
      !initialValuesRef.value.channel ||
      initialValuesRef.value.channel === "")
  ) {
    return true;
  }
  if (
    initialValuesRef.value.type === "NTFY" &&
    (!initialValuesRef.value.webhook || initialValuesRef.value.webhook === "")
  ) {
    return true;
  }
  return false;
});

const getNotificationData = async (): Promise<Notification | null> => {
  const { valid } = await form.value.validate();
  if (!valid || initialValuesRef.value.name === "") {
    return null;
  }
  
  // Create an array of enabled events
  const enabledEvents = EventOptions.filter(
    (event) => eventStates.value[event.value]
  );

  return {
    id: initialValuesRef.value.id,
    enabled: true,
    type: initialValuesRef.value.type,
    name: initialValuesRef.value.name,
    webhook: initialValuesRef.value.webhook,
    token: initialValuesRef.value.token,
    api_key: initialValuesRef.value.api_key,
    channel: initialValuesRef.value.channel,
    events: enabledEvents.map((event) => event.value as NotificationEvent),
  };
};

const testNotification = async () => {
  const data = await getNotificationData();
  if (data) {
    await testNotificationMutation.mutateAsync(data);
  }
};

const submit = async () => {
  const data = await getNotificationData();
  if (data) {
    await createNotificationMutation.mutateAsync(data);
  }
};
</script>

<style scoped>
.tracking-wide {
  letter-spacing: 0.05em !important;
}

.event-list-card {
  background: color-mix(
    in srgb,
    rgb(var(--v-theme-on-surface)) 4%,
    rgb(var(--v-theme-surface))
  ) !important;
  border-color: rgba(var(--v-theme-on-surface), 0.12) !important;
}

.event-list :deep(.v-list-item-title.event-title),
.event-list :deep(.event-title) {
  color: rgb(var(--v-theme-on-surface)) !important;
  opacity: 1;
}

.event-list :deep(.v-list-item-subtitle.event-subtitle),
.event-list :deep(.event-subtitle) {
  color: rgba(var(--v-theme-on-surface), 0.65) !important;
  opacity: 1;
}
</style>
