import {defineStore} from 'pinia'
import {
    DeleteMethodFromFavourites,
    DeleteServiceFromFavourites,
    GetFavouriteServices,
    SyncServiceMethodsWithPaas, UpdateFavouriteService
} from "../../wailsjs/go/services/App";
import {NText, NTooltip, TreeOption, useDialog} from "naive-ui";
import {NIcon, useNotification} from "naive-ui";
import {h, ref} from "vue";
import {BookStar24Filled, MoreHorizontal32Filled} from '@vicons/fluent'
import {Kubernetes, Http} from '@vicons/carbon'
import NotificationError from "../components/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {useServicesStore} from "@/store/services";
import TreeActionsButton from "@/components/TreeActionsButton.vue"
import {SERVICE_ACTIONS_LIST, ACTION_DELETE, ACTION_SYNC, METHODS_ACTIONS_LIST} from "@/constant/constant";
import {models} from "../../wailsjs/go/models";
import Header = models.Header;
import {newExpression} from "@babel/types";

export interface TreeNodeOptionsWithJsonSchema extends TreeOption {
    jsonSchema?: {serviceIndex: number, methodIndex: number, jsonSchema: string};
    serviceName?: string;
    headers?: Header[]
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
        selectedJsonSchema: {serviceIndex: 0, methodIndex: 0, jsonSchema: "{\n}"},
        isValidationSchemeErr: false,
        selectedMethodName: "",
        selectedService: "",
        selectedHeaders: [] as Header[],
        defaultExpandedKeys: [] as String[],
        url: "",

        selectedAction: '',
        servicesActionList: wrapWithTooltip(SERVICE_ACTIONS_LIST),
        methodsActionList: METHODS_ACTIONS_LIST,
    }),

    getters: {
        getTreeData: (state) => state.treeData,
        getSelectedJsonSchema: (state) => state.selectedJsonSchema,
        getSelectedMethodName: (state) => state.selectedMethodName,
        getIsValidationSchemeErr: (state) => state.isValidationSchemeErr,
        getSelectedAction: (state) => state.selectedAction,
        getServicesActionList: (state) => state.servicesActionList,
        getMethodsActionList: (state) => state.methodsActionList,
        getUrl: (state) => state.url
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
                        map((service, serviceIndex) => {
                            this.defaultExpandedKeys.push(service.Name)
                            return {
                                key: service.Name,
                                label: service.Name,
                                prefix: () =>
                                    h(NIcon, {color:'#4B78E6'}, {
                                        default: () => h(Kubernetes)
                                    }),
                                suffix: () =>
                                    h(TreeActionsButton, {
                                        serviceName: service.Name,
                                        onClick: (e: any) => {
                                            console.log("Custom button clicked for Node 1", e);
                                        },
                                    }, {
                                        default: () =>
                                            h(NIcon, { color: "#404043" }, {
                                                default: () => h(MoreHorizontal32Filled),
                                            }),
                                    }),
                                children: service.Methods.map((method, methodIndex) => {
                                    return {
                                        key: method.Name,
                                        label: method.Name,
                                        prefix: () =>
                                            h(NIcon, {color:'#FFA24E'}, {
                                                default: () => h(Http)
                                            }),
                                        jsonSchema: {serviceIndex: serviceIndex, methodIndex: methodIndex, jsonSchema: method.JsonSchema},
                                        serviceName: service.Name,
                                        headers: method.Headers,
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

        setSelected(jsonSchema: {serviceIndex: number, methodIndex: number, jsonSchema: string},
                    methodName: string, selectedService:
                    string, headers: Header[]) {
            if (this.selectedJsonSchema) {
                this.selectedJsonSchema = jsonSchema
            }
            this.selectedMethodName = methodName
            this.selectedService = selectedService
            this.selectedHeaders = headers
        },

        setIsValidationSchemeErr(value: boolean) {
            this.isValidationSchemeErr = value
        },

        handleSelectedServiceAction(key: string,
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
                                servicesStore.unFavouriteCurrentService(serviceName)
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
        },
        handleSelectedMethodAction(key: string,
                             methodName: string,
                             dialog: ReturnType<typeof useDialog>,
                             notification: ReturnType<typeof useNotification>) {
            switch (key) {
                case ACTION_DELETE:
                    dialog.warning({
                        title: 'Confirm',
                        content: 'Are you sure?',
                        positiveText: 'Sure',
                        negativeText: 'Not Sure',
                        onPositiveClick: () => {
                            DeleteMethodFromFavourites(methodName).then(() => {
                                this.fetchFavouriteServices(notification)
                            }).catch(error => {
                                notification.error({
                                    title: 'Delete from favourite method',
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
                default:
                    this.selectedAction = ''
            }
        },
        updateHeader(index: number, field: keyof Header, value: string) {
            this.selectedHeaders[index][field] = value;
        },
        deleteHeader(index: number) {
            this.selectedHeaders.splice(index, 1);
        },
        addHeader() {
            this.selectedHeaders.push({name: '', value: ''});
        },

        setSelectedJsonSchema(newJsonSchema: string, notification: ReturnType<typeof useNotification>) {
            UpdateFavouriteService(this.selectedMethodName, {
                JsonSchema: newJsonSchema
            }).then(() => {
                this.selectedJsonSchema.jsonSchema = newJsonSchema
            }).catch( error => {
                notification.error({
                    title: 'Update favourite service',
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

        setUrl(url: string) {
            this.url = url
        },

        updateUrl(url: string) {
            this.url = url
        },
    },
})
