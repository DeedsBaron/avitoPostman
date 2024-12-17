import {defineStore} from 'pinia'
import {
    AddCustomHandlerToService,
    DeleteMethodFromFavourites,
    DeleteServiceFromFavourites,
    GetFavouriteServices, GetServiceNameToPortMap,
    SyncServiceMethodsWithPaas, UpdateFavouriteService
} from "../../wailsjs/go/services/App";
import {NInput, NText, NTooltip, TreeOption, useDialog} from "naive-ui";
import {NIcon, useNotification} from "naive-ui";
import {h, ref, shallowRef} from "vue";
import {MoreHorizontal32Filled} from '@vicons/fluent'
import {Kubernetes, Http} from '@vicons/carbon'
import NotificationError from "../components/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {useServicesStore} from "@/store/services";
import TreeActionsButton from "@/components/TreeActionsButton.vue"
import {SERVICE_ACTIONS_LIST, ACTION_DELETE, ACTION_SYNC, METHODS_ACTIONS_LIST, ACTION_ADD_HANDLER} from "@/constant/constant";
import {models} from "../../wailsjs/go/models";
import Header = models.Header;
import dialogWrap from "@/helpers/dialog_wrap";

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
        treeData: shallowRef([] as TreeNodeOptionsWithJsonSchema[]),
        selectedJsonSchema: {serviceIndex: 0, methodIndex: 0, jsonSchema: "{\n}"},
        isValidationSchemeErr: false,
        selectedMethodName: "",
        selectedService: "",
        selectedHeaders: [] as Header[],
        defaultExpandedKeys: [] as String[],
        url: "",
        isMouseInTree: false,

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
        getUrl: (state) => state.url,
    },

    actions: {
        fetchFavouriteServices(notification: ReturnType<typeof useNotification>) {
            GetFavouriteServices().then(result => {
                console.log('getfauvouriteservices success', result)
                if (result === null) {
                    this.treeData = []
                    return
                }
                this.treeData = [...result].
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
                        children: service.Methods.
                        sort((a, b) => a.Name.localeCompare(b.Name)).
                        map((method, methodIndex) => {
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
                             showDialog: ReturnType<typeof dialogWrap>,
                             notification: ReturnType<typeof useNotification>) {
            this.selectedAction = key

            switch (key) {
                case ACTION_DELETE:
                    this.deleteService(serviceName,showDialog,notification)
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
                case ACTION_ADD_HANDLER:
                    const val = ref('')
                    showDialog({
                        type: 'info',
                        title: 'Add new brief method',
                        content: () => h(NInput, {
                            type: 'text',
                            placeholder: 'Enter method name',
                            value: val.value,
                            onInput: (value) => {
                                val.value = value
                                console.log('value', value)
                            }
                        }),
                        positiveText: 'Add',
                        onPositiveClick: () => {
                            console.log('add custom handler', serviceName, val.value)
                            AddCustomHandlerToService(serviceName, val.value).then(() => {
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
                        }
                    })
                    break
                default:
                    this.selectedAction = ''
            }
        },
        handleSelectedMethodAction(key: string,
                             methodName: string,
                             showDialog: ReturnType<typeof dialogWrap>,
                             notification: ReturnType<typeof useNotification>) {
            switch (key) {
                case ACTION_DELETE:
                    this.deleteMethod(methodName,showDialog,notification)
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
            UpdateFavouriteService(this.selectedService, this.selectedMethodName, {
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

        async fetchServiceStoreToPort(notification: ReturnType<typeof useNotification>): Promise<string> {
           return GetServiceNameToPortMap().then((result) => {
                return result[this.selectedService] || ''
            }).catch( error => {
                notification.error({
                    title: 'fetch service name to port map',
                    content: () =>
                        h(NotificationError, {
                            error: error,
                        }),
                    meta: Now(),
                    keepAliveOnHover: true,
                    closable: true,
                })
                return ''
            })
        },

        async updateMethodName(newMethodName: string, notification: ReturnType<typeof useNotification>) {
            return UpdateFavouriteService(this.selectedService, this.selectedMethodName, {
                MethodName: newMethodName
            }).then(() => {
                this.selectedMethodName = newMethodName
                console.log('UpdateFavouriteService success')
            }).catch(error => {
                    notification.error({
                        title: 'Update favourite service',
                        content: () =>
                            h(NotificationError, {
                                error: error,
                            }),
                        meta: Now(),
                        keepAliveOnHover: true,
                        closable: true,
                    });
                    throw error;
                });
        },

        deleteService(serviceName: string,
                      showDialog: ReturnType<typeof dialogWrap>,
                      notification: ReturnType<typeof useNotification>) {
            showDialog({
                type: 'warning',
                title: 'Confirm',
                content: () => h('div', [
                    h('span', 'Are you sure? The service '),
                    h('span', {
                        style: {
                            color: '#4B78E6',
                        }
                    }, serviceName),
                    h('span', ' and all its methods will be deleted'),
                ]),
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
        },

        deleteMethod(methodName: string,
                     showDialog: ReturnType<typeof dialogWrap>,
                     notification: ReturnType<typeof useNotification>) {
            showDialog({
                type: 'warning',
                title: 'Confirm',
                content: () => h('div', [
                    h('span', 'Are you sure? The method '),
                    h('span', {
                        style: {
                            color: '#8CB4CD',
                        }
                    }, methodName),
                    h('span', ' will be deleted'),
                ]),
                positiveText: 'Sure',
                negativeText: 'Not Sure',
                onPositiveClick: () => {
                    DeleteMethodFromFavourites(methodName).then(() => {
                        this.fetchFavouriteServices(notification)
                    }).catch(error => {
                        notification.error({
                            title: `Delete ${methodName} from favourite method`,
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
        },

        setIsMouseInTree(isMouseInTree: boolean) {
            this.isMouseInTree = isMouseInTree
        }
    },
})
