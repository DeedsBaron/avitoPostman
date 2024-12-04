import {defineStore} from 'pinia'
import {GetFavouriteServices} from "../../wailsjs/go/services/App";
import type {TreeOption} from "naive-ui";
import {NIcon, useNotification} from "naive-ui";
import {h} from "vue";
import {BookStar24Filled} from '@vicons/fluent'
import {Kubernetes, Http} from '@vicons/carbon'
import NotificationError from "../components/NotificationError.vue";
import {Now} from "@/helpers/utils";

export interface TreeNodeOptionsWithJsonSchema extends TreeOption {
    jsonSchema?: string;
    serviceName?: string;
}

export const useFavouriteServiceStore = defineStore('favouriteServiceStore', {
    state: () => ({
        treeData: [] as TreeNodeOptionsWithJsonSchema[],
        selectedJsonSchema: "{\n}",
        selectedMethodName: "",
        selectedService: "",
    }),

    getters: {
        getTreeData: (state) => state.treeData,
        getSelectedJsonSchema: (state) => state.selectedJsonSchema,
        getSelectedMethodName: (state) => state.selectedMethodName,
    },

    actions: {
        fetchFavouriteServices(notification: ReturnType<typeof useNotification>) {
            GetFavouriteServices().then(result => {
                console.log('getfauvouriteservices success', result)
                if (result === null) {
                    this.treeData = [
                        {
                            key: 'Favourite services',
                            label: 'Favourite services',
                            prefix: () =>
                                h(NIcon, null, {
                                    default: () => h(BookStar24Filled)
                                }),
                        }]
                    return
                }
                this.treeData = [
                    {
                        key: 'Favourite services',
                        label: 'Favourite services',
                        prefix: () =>
                            h(NIcon, null, {
                                default: () => h(BookStar24Filled)
                            }),

                        children: result.map(service => {
                            return {
                                key: service.Name,
                                label: service.Name,
                                prefix: () =>
                                    h(NIcon, null, {
                                        default: () => h(Kubernetes)
                                    }),
                                children: service.Methods.map(method => {
                                    return {
                                        key: method.Name,
                                        label: method.Name,
                                        prefix: () =>
                                            h(NIcon, null, {
                                                default: () => h(Http)
                                            }),
                                        jsonSchema: method.JsonSchema,
                                        serviceName: service.Name,
                                    }
                                })
                            }
                        })
                    },
                ]
            }).catch(error => {
                notification.error({
                    title: 'Fetch favourite services',
                    content: () =>
                        h(NotificationError, {
                            error: error,
                        }),
                    meta: Now(),
                    keepAliveOnHover: true,
                    closable: true,
                })
            })
        },

        setSelectedJsonSchema(jsonSchema: string, methodName: string, selectedService: string) {
            this.selectedJsonSchema = jsonSchema
            this.selectedMethodName = methodName
            this.selectedService = selectedService
        },
    }
})
