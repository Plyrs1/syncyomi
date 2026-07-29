<template>
  <v-app-bar app fixed class="border-b" elevation="0">
    <v-toolbar-title class="text-capitalize font-weight-bold" style="cursor: pointer" @click="$router.push('/')">
      <div class="d-flex align-center">
        <v-img
          class="d-none d-sm-block mx-1 mr-3"
          height="32"
          max-height="32"
          max-width="40"
          src="@/assets/logo.png"
        ></v-img>
        <span class="text-h6 tracking-tight">SyncYomi</span>
      </div>
    </v-toolbar-title>

    <template v-if="showToolbarItems">
      <div class="d-flex h-100 align-center px-4 gap-2">
        <v-btn
          to="/"
          variant="text"
          :color="$route.path === '/' ? 'primary' : 'default'"
          class="text-none font-weight-medium"
        >
          Dashboard
        </v-btn>

        <v-btn
          to="/logs"
          variant="text"
          :color="$route.path === '/logs' ? 'primary' : 'default'"
          class="text-none font-weight-medium"
        >
          Logs
        </v-btn>

        <v-btn
          to="/settings"
          variant="text"
          :color="$route.path === '/settings' ? 'primary' : 'default'"
          class="text-none font-weight-medium"
        >
          Settings
        </v-btn>
      </div>
    </template>

    <v-spacer></v-spacer>

    <template v-if="showToolbarItems" #append>
      <v-btn
        variant="outlined"
        color="error"
        class="text-none px-4"
        size="small"
        prepend-icon="mdi-logout-variant"
        @click="mutation.mutate()"
      >
        Logout
      </v-btn>
    </template>
  </v-app-bar>

  <template v-if="!showToolbarItems">
    <v-bottom-navigation grow color="primary" class="border-t" elevation="0">
      <v-btn to="/" value="dashboard">
        <v-icon>mdi-view-dashboard</v-icon>
        <span>Dashboard</span>
      </v-btn>

      <v-btn to="/logs" value="logs">
        <v-icon>mdi-text-box-multiple-outline</v-icon>
        <span>Logs</span>
      </v-btn>

      <v-btn to="/settings" value="settings">
        <v-icon>mdi-cog-outline</v-icon>
        <span>Settings</span>
      </v-btn>

      <v-btn value="logout" @click="mutation.mutate()">
        <v-icon color="error">mdi-logout-variant</v-icon>
        <span class="text-error">Logout</span>
      </v-btn>
    </v-bottom-navigation>
  </template>

  <v-snackbar
    v-model="snackbar"
    :color="snackbarColor"
    timeout="5000"
    variant="flat"
    elevation="4"
  >
    {{ snackbarMessage }}
    <template #actions>
      <v-btn color="white" variant="text" @click="snackbar = false">
        Close
      </v-btn>
    </template>
  </v-snackbar>
</template>

<script lang="ts" setup>
import { useDisplay } from "vuetify";
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useMutation } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { useAuthStore } from "@/store/auth/authStore";

const { width } = useDisplay();
const router = useRouter();
const authStore = useAuthStore();
const snackbar = ref<boolean>(false);
const snackbarMessage = ref<string>("Logout successful!");
const snackbarColor = ref<string>("success");

const showToolbarItems = computed(() => {
  return width.value > 700;
});

const mutation = useMutation({
  mutationFn: async () => {
    await APIClient.auth.logout();
  },
  onSuccess: () => {
    authStore.logout();
    router.push({ name: "Login" });
  },
  onError: () => {
    snackbarColor.value = "error";
    snackbarMessage.value = "Logout failed. Please try again.";
    snackbar.value = true;
  },
});
</script>
