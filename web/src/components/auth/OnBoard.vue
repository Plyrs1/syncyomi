<template>
  <div class="auth-page">
    <div class="auth-container">
      <router-link to="/" class="brand">
        <svg viewBox="0 0 24 24">
          <path d="M12,2A10,10 0 0,1 22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2M12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20A8,8 0 0,0 20,12A8,8 0 0,0 12,4M11,16.5L6.5,12L7.91,10.59L11,13.67L16.59,8.09L18,9.5L11,16.5Z"/>
        </svg>
      </router-link>

      <div class="auth-card">
        <h1 class="auth-title">Welcome to SyncYomi</h1>
        <p class="auth-desc">Create the primary admin account. This is a single-user instance.</p>
        
        <form @submit.prevent="submit">
          <div class="form-group">
            <label for="username">Username</label>
            <input 
              id="username" 
              v-model="username" 
              type="text" 
              class="form-control" 
              placeholder="Choose a username" 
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
            <div class="helper-text" :class="{ 'error-text': showErrors && !isPasswordValid }">
              <span v-if="showErrors && rules.required(password) !== true">{{ rules.required(password) }}</span>
              <span v-else-if="showErrors && rules.min(password) !== true">{{ rules.min(password) }}</span>
              <span v-else>Make it secure. There is no password recovery.</span>
            </div>
          </div>

          <div class="form-group">
            <label for="confirm">Confirm Password</label>
            <input 
              id="confirm" 
              v-model="passwordConfirm" 
              type="password" 
              class="form-control" 
              placeholder="••••••••"
              :class="{ 'has-error': showErrors && !isPasswordConfirmValid }"
            >
            <div v-if="showErrors && !isPasswordConfirmValid" class="helper-text error-text">
              <span v-if="rules.required(passwordConfirm) !== true">{{ rules.required(passwordConfirm) }}</span>
              <span v-else-if="rules.match(passwordConfirm) !== true">{{ rules.match(passwordConfirm) }}</span>
            </div>
          </div>

          <button type="submit" class="btn-submit">Create Account</button>
        </form>
      </div>
    </div>

    <v-snackbar
      v-model="snackbar"
      color="red"
      multi-line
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
import { ref, computed } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { useRouter } from "vue-router";
import { useAuthStore } from "@/store/auth/authStore";

interface InputValues {
  username: string;
  password1: string;
  password2: string;
}

const router = useRouter();
const username = ref<string>("");
const password = ref<string>("");
const passwordConfirm = ref<string>("");
const snackbar = ref<boolean>(false);
const message = ref<string>(
  "Failed to create account! currently only one account is allowed, make sure browser cookies are cleared.",
);
const authStore = useAuthStore();
const showErrors = ref(false);

const rules = {
  required: (value: string) => !!value || "Required.",
  min: (v: string) => v.length >= 8 || "Min 8 characters",
  match: (v: string) => v === password.value || "Passwords must match",
};

const isUsernameValid = computed(() => rules.required(username.value) === true);
const isPasswordValid = computed(() => rules.required(password.value) === true && rules.min(password.value) === true);
const isPasswordConfirmValid = computed(() => rules.required(passwordConfirm.value) === true && rules.match(passwordConfirm.value) === true);

const mutation = useMutation({
  mutationFn: async (values: InputValues) => {
    await APIClient.auth.onboard(values.username, values.password1);
  },
  onSuccess: async (_, variables: InputValues) => {
    authStore.login(variables.username);
    await APIClient.auth.login(variables.username, variables.password1);
    router.push("/");
  },
  onError: () => {
    snackbar.value = true;
  },
});

const submit = () => {
  showErrors.value = true;
  if (!isUsernameValid.value || !isPasswordValid.value || !isPasswordConfirmValid.value) return;
  
  mutation.mutate({
    username: username.value,
    password1: password.value,
    password2: passwordConfirm.value,
  });
};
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
  max-width: 440px;
}

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  margin-bottom: 2rem;
  text-decoration: none;
  color: var(--text-1);
}

.brand svg {
  width: 56px;
  height: 56px;
  color: var(--primary);
  fill: currentColor;
}

.auth-card {
  background: var(--surface-1);
  border: 1px solid var(--border);
  border-radius: var(--radius-card);
  padding: 2.5rem;
  box-shadow: 0 8px 32px rgba(0,0,0,0.4);
}

.auth-title {
  font-size: 1.5rem;
  font-weight: 600;
  margin: 0 0 0.5rem 0;
}

.auth-desc {
  color: var(--text-2);
  font-size: 0.9375rem;
  margin: 0 0 2rem 0;
  line-height: 1.4;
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
  padding: 0.875rem;
  border-radius: var(--radius-sm);
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  margin-top: 1.5rem;
  transition: background 0.2s;
  box-sizing: border-box;
}

.btn-submit:hover {
  background: var(--primary-hover);
}
</style>
