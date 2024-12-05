import { defineStore } from 'pinia'
import {ENV_LIST} from "../constant/constant";

export const useEnvStore = defineStore('envStore', {
    state: () => ({
        selectedEnv: null as {label: string, key: string, url: string} | null,
        env: ENV_LIST
    }),

    getters: {
        getSelectedEnv: (state) => state.selectedEnv,
        getEnv: (state) => state.env
    },

    actions: {
        setSelectedMethod(env: {label: string, key: string, url: string}) {
            this.selectedEnv = env;
        },

        fetchLocalPort() {

        }
    },
})
