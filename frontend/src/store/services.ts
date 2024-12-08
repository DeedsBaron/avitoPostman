import {defineStore} from 'pinia'
import {CreateFavouriteService, GetServices} from "../../wailsjs/go/services/App";
import {useNotification} from "naive-ui";
import {h} from "vue";
import NotificationError from "../components/NotificationError.vue";
import {Now} from "@/helpers/utils";


export interface Service {
    name: string,
    isFavourite: boolean
}

export const useServicesStore = defineStore('servicesStore', {
    state: () => ({
        serviceList: {} as { [key: string]: boolean },
        selectedService: null as Service | null,
        isExpanded: false,
    }),

    getters: {
        getServiceList: (state) => state.serviceList,
        getSelectedService: (state) => state.serviceList,
        getIsExpanded: (state) => state.isExpanded,
    },

    actions: {
        fetchServiceList(notification: ReturnType<typeof useNotification>) {
            GetServices().then(result => {
                console.log('get services', result)
                this.serviceList = result
            }).catch(error => {
                notification.error({
                    title: 'Fetch service list',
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

        setSelectedService(service: Service, notification: ReturnType<typeof useNotification>) {
            // добавляем в избранное
            if (!this.serviceList[service.name]) {
                CreateFavouriteService(service.name).then(() => {
                    this.selectedService = service
                    this.serviceList[service.name] = true
                }).catch(error => {
                    notification.error({
                        title: 'Set selected service',
                        content: () =>
                            h(NotificationError, {
                                error: error,
                            }),
                        meta: Now(),
                        keepAliveOnHover: true,
                        closable: true,
                    })
                })
            }
        },

        unFavouriteCurrentService(serviceName: string) {
            this.serviceList[serviceName] = false
        },

        setIsExpanded(value: boolean) {
            this.isExpanded = value
        },
    }
})
