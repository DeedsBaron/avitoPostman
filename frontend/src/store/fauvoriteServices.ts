import {defineStore} from 'pinia'
import {
    DeleteServiceFromFavourites,
    GetFavouriteServices,
    SyncServiceMethodsWithPaas
} from "../../wailsjs/go/services/App";
import {NText, NTooltip, TreeOption, useDialog} from "naive-ui";
import {NIcon, useNotification} from "naive-ui";
import {h} from "vue";
import {BookStar24Filled, MoreHorizontal32Filled} from '@vicons/fluent'
import {Kubernetes, Http} from '@vicons/carbon'
import NotificationError from "../components/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {useServicesStore} from "@/store/services";
import TreeButton from "@/components/TreeButton.vue"
import {SERVICE_ACTIONS_LIST, ACTION_DELETE, ACTION_SYNC} from "@/constant/constant";

export interface TreeNodeOptionsWithJsonSchema extends TreeOption {
    jsonSchema?: string;
    serviceName?: string;
}

const wrapWithTooltip = (actions: { key: string; label: string; tooltip: string }[]) => {
    return actions.map((action) => ({
        key: action.key,
        label: () =>
            h(
                NTooltip,
                { trigger: "hover", placement: "right" },
                {
                    default: () => action.tooltip,
                    trigger: () =>
                        h(NText, { strong: true }, action.label)
                }
            ),
    }));
};

export const useFavouriteServiceStore = defineStore('favouriteServiceStore', {
    state: () => ({
        treeData: [] as TreeNodeOptionsWithJsonSchema[],
        selectedJsonSchema: "{\n}",
        isValidationSchemeErr: false,
        selectedMethodName: "",
        selectedService: "",

        selectedAction: '',
        servicesActionList: wrapWithTooltip(SERVICE_ACTIONS_LIST)
    }),

    getters: {
        getTreeData: (state) => state.treeData,
        getSelectedJsonSchema: (state) => state.selectedJsonSchema,
        getSelectedMethodName: (state) => state.selectedMethodName,
        getIsValidationSchemeErr: (state) => state.isValidationSchemeErr,
        getSelectedAction: (state) => state.selectedAction,
        getServicesActionList: (state) => state.servicesActionList,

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
                                h(NIcon, {color: '#72DD8B'}, {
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
                            h(NIcon, {color: '#72DD8B'}, {
                                default: () => h(BookStar24Filled)
                            }),

                        children: result.
                        sort((a, b) => a.Name.localeCompare(b.Name)).
                        map(service => {
                            return {
                                key: service.Name,
                                label: service.Name,
                                prefix: () =>
                                    h(NIcon, {color:'#4B78E6'}, {
                                        default: () => h(Kubernetes)
                                    }),
                                suffix: () =>
                                    h(TreeButton, {
                                        serviceName: service.Name,
                                        onClick: (e: any) => {
                                            console.log("Custom button clicked for Node 1", e);
                                        },
                                    }, {
                                        // Default slot to pass the icon
                                        default: () =>
                                            h(NIcon, { color: "#404043" }, {
                                                default: () => h(MoreHorizontal32Filled),
                                            }),
                                    }),
                                children: service.Methods.map(method => {
                                    return {
                                        key: method.Name,
                                        label: method.Name,
                                        prefix: () =>
                                            h(NIcon, {color:'#FFA24E'}, {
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

        setIsValidationSchemeErr(value: boolean) {
            this.isValidationSchemeErr = value
        },

        handleSelectedAction(key: string,
                             serviceName: string,
                             dialog: ReturnType<typeof useDialog>,
                             notification: ReturnType<typeof useNotification>) {
            this.selectedAction = key

            switch (key) {
                case ACTION_DELETE:
                    dialog.warning({
                        title: 'Confirm',
                        content: 'Are you sure?',
                        positiveText: 'Sure',
                        negativeText: 'Not Sure',
                        onPositiveClick: () => {
                            DeleteServiceFromFavourites(serviceName).then(() => {
                                const servicesStore = useServicesStore()
                                this.fetchFavouriteServices(notification)
                                servicesStore.unFavouriteCurrentService(serviceName)
                            }).catch(error => {
                                notification.error({
                                    title: 'Delete from favourite services',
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
                        onNegativeClick: () => {
                        }
                    })
                    break
                case ACTION_SYNC:
                    SyncServiceMethodsWithPaas(serviceName).then(() => {
                        this.fetchFavouriteServices(notification)
                    }).catch(error => {
                        notification.error({
                            title: 'Delete from favourite services',
                            content: () =>
                                h(NotificationError, {
                                    error: error,
                                }),
                            meta: Now(),
                            keepAliveOnHover: true,
                            closable: true,
                        })
                    })
                    break
                default:
                    this.selectedAction = ''
            }
        }
    },
})
