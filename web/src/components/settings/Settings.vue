<template>
  <div class="ops-page page-enter">
    <!-- Desktop title and layout -->
    <h1 class="ops-page-title ops-page-title-desktop">Settings</h1>

    <!-- Mobile Segmented Nav (Shows only on mobile via CSS) -->
    <div class="ops-mobile-nav-wrapper">
      <nav class="ops-mobile-segmented">
        <div
          v-for="item in navItems"
          :key="item.value"
          class="ops-side-nav-item"
          :class="{ active: tab === item.value }"
          @click="setTab(item.value)"
        >
          <v-icon>{{ item.icon }}</v-icon>
          <span class="ml-2">{{ item.label }}</span>
        </div>
      </nav>
    </div>

    <div class="ops-settings-layout">
      <!-- Desktop Sidebar -->
      <aside class="ops-settings-sidebar">
        <nav class="ops-side-nav-list">
          <a
            v-for="item in navItems"
            :key="item.value"
            class="ops-side-nav-item"
            :class="{ active: tab === item.value }"
            @click.prevent="setTab(item.value)"
          >
            <v-icon>{{ item.icon }}</v-icon>
            {{ item.label }}
          </a>
        </nav>
      </aside>

      <!-- Content Area -->
      <main class="ops-settings-content">
        <!-- Re-trigger animation on tab change by keying on a counter or the tab value itself -->
        <div class="ops-fade-panel" :key="tabKey">
          <Application v-if="tab === 'app'" />
          <Logs v-if="tab === 'logs'" />
          <NotificationSettings v-if="tab === 'notifs'" />
          <ApiKeySettings v-if="tab === 'keys'" />
        </div>
      </main>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, onUnmounted } from "vue";
import Application from "@/components/settings/ApplicationSettings.vue";
import Logs from "@/components/settings/LogsSettings.vue";
import NotificationSettings from "@/components/settings/NotificationSettings.vue";
import ApiKeySettings from "@/components/settings/ApiKeySettings.vue";

const tab = ref("app");
const tabKey = ref(0);

const navItems = [
  { label: "Application", value: "app", icon: "mdi-application" },
  { label: "Log Config", value: "logs", icon: "mdi-file-document-outline" },
  { label: "Notifications", value: "notifs", icon: "mdi-bell-outline" },
  { label: "API Keys", value: "keys", icon: "mdi-key" },
];

const setTab = (val: string) => {
  if (tab.value !== val) {
    tab.value = val;
    tabKey.value++;
    // Update hash deep-link
    window.history.replaceState(null, "", `#${val}`);
  }
};

const applyHash = (hash: string) => {
  if (!navItems.some((item) => item.value === hash)) return;
  if (tab.value === hash) return;
  tab.value = hash;
  tabKey.value++;
};

const handleHashChange = () => {
  applyHash(window.location.hash.substring(1));
};

onMounted(() => {
  applyHash(window.location.hash.substring(1));
  window.addEventListener("hashchange", handleHashChange);
});

onUnmounted(() => {
  window.removeEventListener("hashchange", handleHashChange);
});
</script>
