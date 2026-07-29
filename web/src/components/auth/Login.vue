<template>
  <div class="auth-page">
    <div class="auth-container">
      <router-link to="/" class="brand">
        <svg viewBox="0 0 24 24">
          <path d="M12,2A10,10 0 0,1 22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2M12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20A8,8 0 0,0 20,12A8,8 0 0,0 12,4M11,16.5L6.5,12L7.91,10.59L11,13.67L16.59,8.09L18,9.5L11,16.5Z"/>
        </svg>
        <h1>SyncYomi</h1>
      </router-link>

      <div class="auth-card">
        <h2 class="auth-title">Log in to dashboard</h2>
        
        <form @submit.prevent="submit">
          <div class="form-group">
            <label for="username">Username</label>
            <input 
              id="username" 
              v-model="username" 
              type="text" 
              class="form-control" 
              placeholder="admin" 
              autofocus
              :class="{ 'has-error': showErrors && !isUsernameValid }"
            >
            <div v-if="showErrors && !isUsernameValid" class="helper-text error-text">{{ rules.required(username) }}</div>
          </div>
          
          <div class="form-group">
            <label for="password">Password</label>
            <input 
              id="password" 
              v-model="password" 
              type="password" 
              class="form-control" 
              placeholder="••••••••"
              :class="{ 'has-error': showErrors && !isPasswordValid }"
            >
            <div v-if="showErrors && !isPasswordValid" class="helper-text error-text">{{ rules.required(password) }}</div>
          </div>

          <button type="submit" class="btn-submit">Login</button>
        </form>
      </div>

      <div class="footer">
        Self-hosted manga library sync server
      </div>
    </div>

    <v-snackbar
      v-model="snackbar"
      color="red"
      timeout="5000"
      variant="outlined"
    >
      {{ message }}
      <template #actions>
        <v-btn color="orange" variant="text" @click="snackbar = false">
          Close
        </v-btn>
      </template>
    </v-snackbar>
  </div>
</template>

<script lang="ts" setup>
import { useRouter } from "vue-router";
import { onMounted, ref, computed } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { useAuthStore } from "@/store/auth/authStore";

interface LoginFormFields {
  username: string;
  password: string;
}

const router = useRouter();
const username = ref<string>("");
const password = ref<string>("");
const snackbar = ref<boolean>(false);
const message = ref<string>(
  "Login failed. Please check your username and password."
);
const store = useAuthStore();
const showErrors = ref(false);

const rules = {
  required: (value: string) => !!value || "Required.",
};

const isUsernameValid = computed(() => rules.required(username.value) === true);
const isPasswordValid = computed(() => rules.required(password.value) === true);

const mutation = useMutation({
  mutationFn: async (values: LoginFormFields) => {
    await APIClient.auth.login(values.username, values.password);
  },
  onSuccess: (_, variables: LoginFormFields) => {
    store.login(variables.username);
    router.push("/");
  },
  onError: () => {
    snackbar.value = true;
  },
});

const submit = () => {
  showErrors.value = true;
  if (!isUsernameValid.value || !isPasswordValid.value) return;
  
  mutation.mutate({
    username: username.value,
    password: password.value,
  });
};

onMounted(async () => {
  try {
    const canOnboard = await APIClient.auth.canOnboard();
    if (canOnboard) {
      await router.push({ name: "Onboard" });
    }
  } catch (error) {
    console.error("Error checking onboarding availability:", error);
  }
});
</script>

<style scoped>
.auth-page {
  --primary: #1867C0;
  --primary-hover: #1e7be3;
  --surface-0: #121212;
  --surface-1: #1E1E1E;
  --text-1: #FFFFFF;
  --text-2: rgba(255, 255, 255, 0.7);
  --text-3: rgba(255, 255, 255, 0.5);
  --border: rgba(255, 255, 255, 0.12);
  --error: #FF5252;
  --radius-card: 12px;
  --radius-sm: 6px;

  background-color: var(--surface-0);
  color: var(--text-1);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  width: 100%;
  padding: 1.5rem;
  font-family: system-ui, -apple-system, sans-serif;
  box-sizing: border-box;
}

.auth-container {
  width: 100%;
  max-width: 400px;
}

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  margin-bottom: 2.5rem;
  text-decoration: none;
  color: var(--text-1);
}

.brand svg {
  width: 64px;
  height: 64px;
  color: var(--primary);
  fill: currentColor;
}

.brand h1 {
  font-size: 1.75rem;
  font-weight: 700;
  margin: 0;
  letter-spacing: -0.5px;
}

.auth-card {
  background: var(--surface-1);
  border: 1px solid var(--border);
  border-radius: var(--radius-card);
  padding: 2.5rem 2rem;
  box-shadow: 0 8px 32px rgba(0,0,0,0.4);
}

.auth-title {
  font-size: 1.25rem;
  font-weight: 600;
  margin: 0 0 1.5rem 0;
  text-align: center;
}

.form-group {
  margin-bottom: 1.25rem;
}

.form-group label {
  display: block;
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--text-2);
  margin-bottom: 0.5rem;
}

.form-control {
  width: 100%;
  background: var(--surface-0);
  border: 1px solid var(--border);
  color: var(--text-1);
  padding: 0.75rem 1rem;
  border-radius: var(--radius-sm);
  font-size: 1rem;
  outline: none;
  transition: border-color 0.2s;
  box-sizing: border-box;
}

.form-control:focus {
  border-color: var(--primary);
}

.form-control.has-error {
  border-color: var(--error);
}

.helper-text {
  font-size: 0.75rem;
  color: var(--text-3);
  margin-top: 0.375rem;
}

.error-text {
  color: var(--error);
}

.btn-submit {
  width: 100%;
  background: var(--primary);
  color: white;
  border: none;
  padding: 0.75rem;
  border-radius: var(--radius-sm);
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  margin-top: 1rem;
  transition: background 0.2s;
  box-sizing: border-box;
}

.btn-submit:hover {
  background: var(--primary-hover);
}

.footer {
  margin-top: 2rem;
  text-align: center;
  color: var(--text-3);
  font-size: 0.8125rem;
  line-height: 1.5;
}
</style>
