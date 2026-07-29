/**
 * plugins/vuetify.ts
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Styles
import "@mdi/font/css/materialdesignicons.css";
import "vuetify/styles";

// Composables
import { createVuetify } from "vuetify";
import { mdi } from "vuetify/iconsets/mdi";

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  icons: {
    defaultSet: "mdi",
    sets: {
      mdi,
    },
  },
  theme: {
    defaultTheme: "dark",
    themes: {
      light: {
        colors: {
          primary: "#1867C0",
          secondary: "#5CBBF6",
          success: "#4CAF50",
          warning: "#FFC107",
          error: "#FF5252",
          background: "#F5F5F5",
          surface: "#FFFFFF",
          // Muted chip/header fill — not for hover
          "surface-variant": "#EEEEEE",
        },
      },
      dark: {
        colors: {
          primary: "#1867C0",
          secondary: "#5CBBF6",
          success: "#4CAF50",
          warning: "#FFC107",
          error: "#FF5252",
          surface: "#1E1E1E",
          "surface-light": "#272727",
          background: "#121212",
          // Muted chip/header fill — not for hover (was too bright as hover)
          "surface-variant": "#2A2A2A",
        },
      },
    },
  },
});
