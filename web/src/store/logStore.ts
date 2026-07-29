import {defineStore} from "pinia";
import {ref, watch} from "vue";
import {LogEvent} from "@/types/Logs";

export const useLogsStore = defineStore('logsStore', () => {
  const logs = ref<LogEvent[]>([]);
  const scrollOnNewLog = ref(false);
  const indentLogLines = ref(false);
  const hideWrappedText = ref(false);
  const searchFilter = ref('');
  const filteredLogs = ref<LogEvent[]>([]);
  const isInvalidRegex = ref(false);
  const enabledLevels = ref<Record<string, boolean>>({
    TRC: true,
    DBG: true,
    INF: true,
    WRN: true,
    ERR: true,
    FTL: true,
    PNC: true,
  });

  const addLog = (log: LogEvent) => {
    logs.value.push(log);
  };

  const clearLogs = () => {
    logs.value = [];
    filteredLogs.value = [];
  };

  const toggleLevel = (level: string) => {
    const lvlUpper = level.toUpperCase();
    enabledLevels.value[lvlUpper] = !enabledLevels.value[lvlUpper];
  };

  const applyFilters = () => {
    let tempLogs = logs.value;

    tempLogs = tempLogs.filter(log => {
      const lvlUpper = (log.level || 'INF').toUpperCase();
      return enabledLevels.value[lvlUpper] !== false;
    });

    if (!searchFilter.value.length) {
      filteredLogs.value = tempLogs;
      isInvalidRegex.value = false;
      return;
    }

    try {
      const pattern = new RegExp(searchFilter.value, "i");
      filteredLogs.value = tempLogs.filter(log => pattern.test(log.message));
      isInvalidRegex.value = false;
    } catch {
      filteredLogs.value = [];
      isInvalidRegex.value = true;
    }
  };

  watch(
    [() => logs.value.length, searchFilter, enabledLevels],
    () => {
      applyFilters();
    },
    { deep: true, immediate: true, flush: 'sync' }
  );


  return {
    logs,
    scrollOnNewLog,
    indentLogLines,
    hideWrappedText,
    searchFilter,
    filteredLogs,
    isInvalidRegex,
    enabledLevels,
    addLog,
    clearLogs,
    toggleLevel,
    applyFilters
  }
});
