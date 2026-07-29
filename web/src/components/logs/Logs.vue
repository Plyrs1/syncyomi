<template>
  <div class="page-enter d-flex flex-column" style="height: calc(100vh - 64px);">
    <div class="ops-page d-flex flex-column flex-grow-1" style="min-height: 0;">
      
      <div class="page-header">
        <div class="title-group">
          <h1 class="ops-page-title mb-0">Logs</h1>
          <span class="live-badge">Connected</span>
        </div>
        <div class="header-actions">
          <button title="Clear output" @click="logsStore.clearLogs()">
            <svg viewBox="0 0 24 24"><path d="M19,4H15.5L14.5,3H9.5L8.5,4H5V6H19M6,19A2,2 0 0,0 8,21H16A2,2 0 0,0 18,19V7H6V19Z"/></svg>
            Clear
          </button>
        </div>
      </div>

      <div class="toolbar ops-fade-panel">
        <div class="search-box" :class="{ 'invalid-regex': logsStore.isInvalidRegex }">
          <svg viewBox="0 0 24 24"><path d="M9.5,3A6.5,6.5 0 0,1 16,9.5C16,11.11 15.41,12.59 14.44,13.73L14.71,14H15.5L20.5,19L19,20.5L14,15.5V14.71L13.73,14.44C12.59,15.41 11.11,16 9.5,16A6.5,6.5 0 0,1 3,9.5A6.5,6.5 0 0,1 9.5,3M9.5,5C7,5 5,7 5,9.5C5,12 7,14 9.5,14C12,14 14,12 14,9.5C14,7 12,5 9.5,5Z"/></svg>
          <input 
            v-model="logsStore.searchFilter" 
            type="text" 
            placeholder="Filter by regex or text..." 
          />
        </div>
        
        <div class="toolbar-divider d-none d-md-block"></div>

        <label class="toggle-wrap">
          <input v-model="logsStore.indentLogLines" type="checkbox"> Indent
        </label>

        <label class="toggle-wrap">
          <input type="checkbox" :checked="!logsStore.hideWrappedText" @change="logsStore.hideWrappedText = !($event.target as HTMLInputElement).checked"> Wrap text
        </label>
      </div>

      <div id="terminalOutput" class="terminal ops-fade-panel flex-grow-1">
        <v-virtual-scroll
          ref="virtualScroller"
          :items="logsStore.filteredLogs"
          class="terminal-scroll h-100"
          item-height="24"
        >
          <template #default="{ item }">
            <div
              :class="[
                'log-row',
                item.level.toLowerCase(),
                !logsStore.hideWrappedText ? 'wrap' : '',
                logsStore.indentLogLines ? 'indent' : ''
              ]"
            >
              <div class="log-time">{{ formatTime(item.time) }}</div>
              <div class="log-lvl">{{ item.level }}</div>
              <div class="log-msg">{{ item.message }}</div>
            </div>
          </template>
        </v-virtual-scroll>

        <div class="log-footer">
          <span><svg viewBox="0 0 24 24"><path d="M3,5H21V7H3V5M3,11H21V13H3V11M3,17H21V19H3V17Z"/></svg> {{ logsStore.filteredLogs.length }} lines</span>
          <span class="auto-scroll-indicator" :style="{ opacity: logsStore.scrollOnNewLog ? 1 : 0.5 }" @click="logsStore.scrollOnNewLog = !logsStore.scrollOnNewLog">
            Auto-scroll: {{ logsStore.scrollOnNewLog ? 'ON' : 'OFF' }}
          </span>
        </div>
      </div>

    </div>
  </div>
</template>

<script lang="ts" setup>
import { onBeforeUnmount, onMounted, ref, watch, nextTick } from "vue";
import { useLogsStore } from "@/store/logStore";
import { APIClient } from "@/api/APIClient";
import { format } from "date-fns";
import { VVirtualScroll } from "vuetify/components";
import { LogEvent } from "@/types/Logs";

const logsStore = useLogsStore();
const virtualScroller = ref<VVirtualScroll>();
let es: EventSource;

const formatTime = (time: string) => {
  return format(new Date(time), "HH:mm:ss.SSS");
};

const scrollToBottom = () => {
  if (logsStore.filteredLogs.length > 0) {
    nextTick(() => {
      virtualScroller.value?.scrollToIndex(logsStore.filteredLogs.length - 1);
    });
  }
};

watch(() => logsStore.scrollOnNewLog, () => {
  if (logsStore.scrollOnNewLog) {
    scrollToBottom();
  }
});

watch(() => [logsStore.logs, logsStore.filteredLogs], () => {
  if (logsStore.scrollOnNewLog) {
    scrollToBottom();
  }
}, { deep: true });

watch(() => logsStore.logs.length, (newLength, oldLength) => {
  if (newLength > oldLength && logsStore.scrollOnNewLog) {
    scrollToBottom();
  }
});

watch([() => logsStore.logs, () => logsStore.searchFilter], () => {
  if (!logsStore.searchFilter.length) {
    logsStore.filteredLogs = logsStore.logs;
    logsStore.isInvalidRegex = false;
    return;
  }

  try {
    const pattern = new RegExp(logsStore.searchFilter, "i");
    logsStore.filteredLogs = logsStore.logs.filter(log => pattern.test(log.message));
    logsStore.isInvalidRegex = false;
  } catch {
    logsStore.filteredLogs = [];
    logsStore.isInvalidRegex = true;
  }
}, { immediate: true });

onMounted(() => {
  logsStore.clearLogs();
  es = APIClient.events.logs();

  es.onmessage = (event) => {
    try {
      const newData = JSON.parse(event.data) as LogEvent;
      logsStore.addLog(newData);
    } catch (e) {
      console.error("Error parsing log event:", e);
    }
  };
});

onBeforeUnmount(() => {
  if (es) {
    es.close();
  }
});
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  flex-shrink: 0;
}

.title-group {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.live-badge {
  background: rgba(76, 175, 80, 0.1);
  color: #4CAF50;
  border: 1px solid rgba(76, 175, 80, 0.2);
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 0.75rem;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 4px;
}

.live-badge::before {
  content: '';
  width: 6px;
  height: 6px;
  background: #4CAF50;
  border-radius: 50%;
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% { opacity: 1; }
  50% { opacity: 0.4; }
  100% { opacity: 1; }
}

.header-actions button {
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  color: rgb(var(--v-theme-on-surface));
  padding: 0.5rem 1rem;
  border-radius: 6px;
  font-size: 0.875rem;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  transition: background 0.2s;
}

.header-actions button:hover {
  background: rgba(var(--v-theme-on-surface), 0.05);
}

.header-actions button svg,
.log-footer span svg {
  width: 1rem;
  height: 1rem;
  fill: currentColor;
}

.search-box svg {
  width: 1.25rem;
  height: 1.25rem;
  fill: currentColor;
}

.toolbar {
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-bottom: none;
  border-radius: 12px 12px 0 0;
  padding: 0.75rem 1rem;
  display: flex;
  gap: 1rem;
  align-items: center;
  flex-shrink: 0;
  flex-wrap: wrap;
}

.search-box {
  position: relative;
  flex: 1;
  min-width: 250px;
}

.search-box svg {
  position: absolute;
  left: 0.75rem;
  top: 50%;
  transform: translateY(-50%);
  color: rgba(var(--v-theme-on-surface), 0.5);
}

.search-box input {
  width: 100%;
  background: rgb(var(--v-theme-background));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  color: rgb(var(--v-theme-on-surface));
  padding: 0.5rem 1rem 0.5rem 2.25rem;
  border-radius: 6px;
  font-size: 0.875rem;
  outline: none;
  font-family: monospace;
  transition: border-color 0.2s;
}

.search-box input:focus {
  border-color: rgb(var(--v-theme-primary));
}

.search-box.invalid-regex input {
  border-color: rgb(var(--v-theme-error));
  color: rgb(var(--v-theme-error));
}

.toolbar-divider {
  width: 1px;
  height: 24px;
  background: rgba(var(--v-theme-on-surface), 0.12);
}

.toggle-wrap {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.8125rem;
  color: rgba(var(--v-theme-on-surface), 0.7);
  cursor: pointer;
  user-select: none;
}

.toggle-wrap input {
  cursor: pointer;
}

.terminal {
  background: #0A0A0A;
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 0 0 12px 12px;
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  position: relative;
  display: flex;
  flex-direction: column;
}

.terminal-scroll {
  padding: 0.5rem 0;
}

.log-row {
  display: flex;
  padding: 0.125rem 1rem;
  gap: 1rem;
  border-left: 3px solid transparent;
  min-height: 24px;
}

.log-row:hover {
  background: rgba(255, 255, 255, 0.03);
}

.log-time {
  color: rgba(255, 255, 255, 0.5);
  white-space: nowrap;
  user-select: none;
}

.log-lvl {
  font-weight: 600;
  width: 3ch;
  flex-shrink: 0;
}

.log-msg {
  color: rgba(255, 255, 255, 0.7);
  word-break: break-all;
  flex-grow: 1;
}

.log-row.wrap .log-msg {
  word-break: normal;
  white-space: pre-wrap;
}

.log-row.indent .log-msg {
  padding-left: 1rem;
}

/* Colors matching mockup and old log types */
.log-row.inf .log-lvl { color: #5CBBF6; }

.log-row.wrn { 
  border-left-color: rgba(255, 193, 7, 0.5); 
  background: rgba(255, 193, 7, 0.05); 
}
.log-row.wrn .log-lvl { color: #FFC107; }
.log-row.wrn .log-msg { color: #fff; }

.log-row.err { 
  border-left-color: #FF5252; 
  background: rgba(255, 82, 82, 0.08); 
}
.log-row.err .log-lvl { color: #FF5252; }
.log-row.err .log-msg { color: #fff; }

.log-row.dbg .log-lvl { color: #9E9E9E; }
.log-row.dbg .log-msg { color: rgba(255, 255, 255, 0.5); }

.log-row.trc .log-lvl { color: #ce93d8; }
.log-row.ftl .log-lvl { color: #FF5252; }
.log-row.pnc .log-lvl { color: #d32f2f; }

.log-footer {
  position: absolute;
  bottom: 1rem;
  right: 2rem;
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  padding: 0.375rem 0.75rem;
  border-radius: 16px;
  font-size: 0.75rem;
  color: rgba(var(--v-theme-on-surface), 0.7);
  display: flex;
  gap: 1rem;
  box-shadow: 0 4px 12px rgba(0,0,0,0.5);
  z-index: 10;
}

.log-footer span {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.auto-scroll-indicator {
  color: rgb(var(--v-theme-primary));
  font-weight: 600;
  cursor: pointer;
  transition: opacity 0.2s;
}

@media (max-width: 768px) {
  .toolbar {
    flex-direction: column;
    align-items: stretch;
  }
  .search-box {
    width: 100%;
  }
  .log-footer {
    right: 1rem;
    bottom: 1rem;
  }
}
</style>
