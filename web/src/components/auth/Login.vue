<template>
  <v-container class="fill-height d-flex align-center flex-wrap">
    <v-row class="align-center justify-center">
      <v-col md="8" sm="12">
        <h1 class="text-center text-uppercase text-display-large">SYNCYOMI</h1>
        <v-sheet
          class="pa-4 mx-auto mt-5"
          elevation="5"
          max-width="600"
          rounded="lg"
          width="100%"
        >
          <v-container v-if="!resetMode">
            <v-form v-model="valid" @submit.prevent="submit()">
              <v-row>
                <v-col cols="12">
                  <v-text-field
                    v-model="username"
                    :rules="[rules.required]"
                    dense
                    label="Username"
                    prepend-inner-icon="mdi-account"
                    rounded
                    variant="outlined"
                  ></v-text-field>
                </v-col>
                <v-col cols="12">
                  <v-text-field
                    v-model="password"
                    :rules="[rules.required]"
                    dense
                    label="Password"
                    prepend-inner-icon="mdi-lock"
                    rounded
                    type="password"
                    variant="outlined"
                  ></v-text-field>
                </v-col>
              </v-row>

              <v-divider class="mb-4"></v-divider>

              <div class="text-end">
                <v-btn
                  block
                  class="text-uppercase"
                  color="green"
                  rounded
                  type="submit"
                  variant="flat"
                  :loading="mutation.isPending.value"
                >
                  Login
                </v-btn>
              </div>
            </v-form>

            <div class="mt-4 text-center">
              <v-btn variant="text" size="small" @click="resetMode = true; resetStep = 1">
                Forgot password?
              </v-btn>
            </div>
          </v-container>

          <v-container v-else>
            <h3 class="text-h6 mb-4 text-center">Reset Password</h3>
            
            <v-form v-if="resetStep === 1" v-model="resetValid1" @submit.prevent="requestResetCode">
              <p class="mb-4 text-body-2">Enter your username to request a verification code.</p>
              
              <v-text-field
                v-model="username"
                :rules="[rules.required]"
                dense
                label="Username"
                prepend-inner-icon="mdi-account"
                rounded
                variant="outlined"
              ></v-text-field>
              
              <div class="d-flex justify-space-between mt-4">
                <v-btn variant="text" @click="resetMode = false">Cancel</v-btn>
                <v-btn color="primary" type="submit" :loading="resetMutation.isPending.value">Request reset code</v-btn>
              </div>
            </v-form>

            <v-form v-else-if="resetStep === 2" v-model="resetValid2" @submit.prevent="submitPasswordReset">
              <p class="mb-4 text-body-2 text-info">
                If the user exists, a verification code was printed in the server console. Enter it below.
              </p>
              
              <v-text-field
                v-model="resetCode"
                :rules="[rules.required]"
                dense
                label="Verification Code"
                prepend-inner-icon="mdi-key-chain"
                rounded
                variant="outlined"
              ></v-text-field>
              
              <v-text-field
                v-model="newPassword"
                :rules="[rules.required]"
                dense
                label="New Password"
                prepend-inner-icon="mdi-lock"
                rounded
                type="password"
                variant="outlined"
              ></v-text-field>
              
              <v-text-field
                v-model="confirmPassword"
                :rules="[rules.required, rules.passwordMatch]"
                dense
                label="Confirm Password"
                prepend-inner-icon="mdi-lock-check"
                rounded
                type="password"
                variant="outlined"
              ></v-text-field>
              
              <div class="d-flex justify-space-between mt-4">
                <v-btn variant="text" @click="resetMode = false">Cancel</v-btn>
                <v-btn color="primary" type="submit" :loading="resetMutation.isPending.value">Reset password</v-btn>
              </div>
            </v-form>
          </v-container>
        </v-sheet>

        <v-snackbar
          v-model="snackbar"
          :color="snackbarColor"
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
      </v-col>
    </v-row>
  </v-container>
</template>

<script lang="ts" setup>
import { useRouter } from "vue-router";
import { onMounted, ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { APIClient } from "@/api/APIClient";
import { useAuthStore } from "@/store/auth/authStore";

interface LoginFormFields {
  username: string;
  password: string;
}

const router = useRouter();
const valid = ref<boolean>(false);
const username = ref<string>("");
const password = ref<string>("");

// Password reset state
const resetMode = ref(false);
const resetStep = ref(1);
const resetValid1 = ref(false);
const resetValid2 = ref(false);
const resetCode = ref("");
const newPassword = ref("");
const confirmPassword = ref("");

// General snackbar state
const snackbar = ref<boolean>(false);
const snackbarColor = ref<string>("red");
const message = ref<string>("Login failed. Please check your username and password.");
const store = useAuthStore();

const rules = {
  required: (value: string) => !!value || "Required.",
  passwordMatch: (value: string) => value === newPassword.value || 'Passwords do not match',
};

const mutation = useMutation({
  mutationFn: async (values: LoginFormFields) => {
    await APIClient.auth.login(values.username, values.password);
  },
  onSuccess: (_, variables: LoginFormFields) => {
    store.login(variables.username);
    router.push("/");
  },
  onError: () => {
    snackbarColor.value = "red";
    message.value = "Login failed. Please check your username and password.";
    snackbar.value = true;
  },
});

const resetMutation = useMutation({
  mutationFn: async (data: {
    username: string;
    code?: string;
    password?: string;
  }) => {
    await APIClient.auth.passwordReset(data);
  },
  onSuccess: (_data, variables) => {
    // Completing a reset includes code + password; issuing a code is username only.
    if (variables.code && variables.password) {
      resetMode.value = false;
      resetStep.value = 1;
      password.value = "";
      resetCode.value = "";
      newPassword.value = "";
      confirmPassword.value = "";

      snackbarColor.value = "success";
      message.value = "Password updated. You can log in.";
      snackbar.value = true;
      return;
    }

    resetStep.value = 2;
  },
  onError: (error: Error) => {
    snackbarColor.value = "red";
    message.value =
      error.message ||
      (resetStep.value === 1
        ? "Failed to request password reset."
        : "Failed to reset password. Please check your code.");
    snackbar.value = true;
  },
});

const submit = () => {
  if (!valid.value) return;
  mutation.mutate({
    username: username.value,
    password: password.value,
  });
};

const requestResetCode = () => {
  if (!resetValid1.value) return;
  resetMutation.mutate({ username: username.value });
};

const submitPasswordReset = () => {
  if (!resetValid2.value) return;
  resetMutation.mutate({
    username: username.value,
    code: resetCode.value,
    password: newPassword.value,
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

<style scoped></style>
