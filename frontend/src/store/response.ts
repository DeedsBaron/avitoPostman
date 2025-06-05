import {defineStore} from 'pinia'
import {SendRequest} from "../../wailsjs/go/http_manager/Service";
import {useNotification} from "naive-ui";
import {h} from "vue";
import NotificationError from "../components/http/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {models} from "../../wailsjs/go/models";
import {NodeInfo} from "@/store/fauvoriteServices";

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
        async fetchResponse(
            url: string,
            nodeInfo: NodeInfo,
            notification: ReturnType<typeof useNotification>
        ): Promise<void> {
            console.log('node info ', nodeInfo)
            return SendRequest(new models.HttpRequest({
                ServiceName: nodeInfo.serviceName,
                MethodName: nodeInfo.methodName,
                RequestBody: nodeInfo.jsonSchema,
                FieldsInfo: nodeInfo.fieldsInfo,
                Headers: nodeInfo.headers,
                MethodType: nodeInfo.methodType,
                IsApico: nodeInfo.isApico,
                Env: nodeInfo.env,
                Url: url,
            })).then(result => {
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
            }).finally(() => {
                return Promise.resolve();
            });
        },

        setResponse(item: models.HttpResponse) {
            this.response = item
        },

        setJsonSchema(schema: string) {
            if (this.response) {
                this.response.JsonSchema = schema
            }
        }
    }
})
