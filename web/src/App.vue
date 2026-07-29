<template>
  <v-app>
    <router-view name="navbar" />
    <v-main>
      <router-view v-slot="{ Component }">
        <Transition name="ops-fade" mode="out-in">
          <component :is="Component" />
        </Transition>
      </router-view>
    </v-main>
  </v-app>
</template>

<script lang="ts" setup>
import { useTheme } from "vuetify";
import { onMounted, onUnmounted } from "vue";

const theme = useTheme();

const updateTheme = () => {
  const pref = localStorage.getItem("theme");
  if (pref === "light") {
    theme.global.name.value = "light";
  } else if (pref === "auto") {
    const isDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
    theme.global.name.value = isDark ? "dark" : "light";
  } else {
    theme.global.name.value = "dark";
  }
};

// Set theme based on local storage value
updateTheme();

const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
const handleSystemThemeChange = () => {
  if (localStorage.getItem("theme") === "auto") {
    updateTheme();
  }
};

const handleStorageChange = (e: StorageEvent) => {
  if (e.key === "theme") {
    updateTheme();
  }
};

onMounted(() => {
  mediaQuery.addEventListener("change", handleSystemThemeChange);
  window.addEventListener("storage", handleStorageChange);
});

onUnmounted(() => {
  mediaQuery.removeEventListener("change", handleSystemThemeChange);
  window.removeEventListener("storage", handleStorageChange);
});
</script>
