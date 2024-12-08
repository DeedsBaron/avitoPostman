import {defineStore} from 'pinia'
import {SendRequest} from "../../wailsjs/go/services/App";
import {useNotification} from "naive-ui";
import {h} from "vue";
import NotificationError from "../components/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {models} from "../../wailsjs/go/models";

export const useResponseStore = defineStore('responseStore', {
    state: () => ({
        response: {} as models.HttpResponse | null,
    }),

    getters: {
        getJsonSchema: (state) => state.response ? state.response.JsonSchema : "",
        getStatusCode: (state) => state.response ? state.response.StatusCode : "",
        getResponseTime: (state) => state.response ? state.response.ResponseTime : ""
    },

    actions: {
        fetchResponse(
            url: string,
            requestBody: string,
            notification: ReturnType<typeof useNotification>) {
            SendRequest({
                Url: url,
                RequestBody: requestBody,
                Headers: [],
            }).then(result => {
                console.log('send req', result)
                this.response = result
            }).catch(error => {
                notification.error({
                    title: 'Sending request',
                    content: () =>
                        h(NotificationError, {
                            error: error,
                        }),
                    meta: Now(),
                    keepAliveOnHover: true,
                    closable: true,
                });
            })
        },
    }
})
