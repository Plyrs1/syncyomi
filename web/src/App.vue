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

const theme = useTheme();

// Set theme based on local storage value
const themePreference = localStorage.getItem("theme");
theme.global.name.value = themePreference === "light" ? "light" : "dark";
</script>
