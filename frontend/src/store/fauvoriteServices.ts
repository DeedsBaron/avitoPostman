import {defineStore} from 'pinia'
import {
    AddCustomHandlerToService,
    CreateCustomService,
    CreateFavouriteServiceFromCURL,
    DeleteMethodFromFavourites,
    DeleteServiceFromFavourites,
    GenerateCurlToClipboard,
    GetDeployedReleases,
    GetFavouriteServices,
    GetHistory,
    GetServiceNameToPortMap,
    SyncJsonSchemaForMethod,
    SyncServiceMethodsWithPaas,
    UpdateFavouriteService,
} from "../../wailsjs/go/http_manager/Service";
import {NIcon, NInput, NCheckbox, NText, NTooltip, TreeOption, useNotification} from "naive-ui";
import {h, ref, shallowRef} from "vue";
import {MoreHorizontal32Filled} from '@vicons/fluent'
import NotificationError from "../components/http/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {useServicesStore} from "@/store/services";
import TreeActionsButton from "@/components/http/TreeActionsButton.vue"
import {
    ACTION_ADD_HANDLER,
    ACTION_ADD_SERVICE,
    ACTION_DELETE,
    ACTION_IMPORT_FROM_CURL,
    ACTION_SYNC,
    ADDING_ACTIONS_LIST,
    LOCAL,
    METHODS_ACTIONS_LIST,
    METHODS_TYPE,
    PROD,
    RESOURCE_MANAGER_DOMAIN,
    RESOURCE_MANAGER_SERVICE_NAME,
    SERVICE_ACTIONS_LIST,
    STAGING,
} from "@/constant/constant";
import {dto, models} from "../../wailsjs/go/models";
import dialogWrap from "@/helpers/dialog_wrap";
import {useDebounceFn} from "@vueuse/core";
import Header = models.Header;
import UpdateRepository = dto.UpdateRepository;

export interface EnvToUrlMap {
    [key: string]: string | null;
}

interface FieldInfo {
    suggestValues: any;
}

interface EnvType {
    label: string,
    key: string,
    url: string,
    children?: EnvType[]
}

const ENV_LIST: EnvType[] = [
    {
        label: 'Local',
        key: LOCAL,
        url:'http://localhost:',
    },
    {
        label: 'Stg',
        key: STAGING,
        url: 'http://staging.k.avito.ru/',
    },
    {
        label: 'Prod',
        key: PROD,
        url: 'https://prod.k.avito.ru/',
    },
]


export interface NodeInfo {
    serviceIndex: number,
    methodIndex: number,
    methodName: string,
    methodType: string,
    isApico: boolean,
    serviceName: string,
    jsonSchema: string,
    headers?: Header[],
    envToUrlMap: EnvToUrlMap
    fieldsInfo: { [key: string]: FieldInfo }
    env: string
    isHistory: boolean,
    dropDownEnv: EnvType[],
}

export interface History {
    id: number,
    methodName: string,
    serviceName: string,
    jsonSchema: string,
    headers?: Header[],
    methodType: string,
    isApico: boolean,
    fieldsInfo: { [key: string]: FieldInfo }
    createdAt: string,
    env: string,
    url: string,
    dropDownEnv: EnvType[],
    responseJsonSchema: string,
    responseStatusCode: number,
    responseTime: number
}

export interface TreeNodeOptionsWithJsonSchema extends TreeOption {
    nodeInfo?: NodeInfo;
}

const wrapWithTooltip = (actions: { key: string; label: string; tooltip?: string }[]) => {
    return actions.map((action) => ({
        key: action.key,
        label: action.tooltip ? () =>
            h(
                NTooltip,
                {trigger: "hover", placement: "right"},
                {
                    default: () => action.tooltip,
                    trigger: () =>
                        h(NText, {strong: true}, action.label)
                }
            ) : action.label
    }));
};

export const useFavouriteServiceStore = defineStore('favouriteServiceStore', {
    state: () => ({
        treeData: shallowRef([] as TreeNodeOptionsWithJsonSchema[]),
        selectedNodeInfo: {
            serviceIndex: 0,
            methodIndex: 0,
            methodName: '',
            methodType: '',
            isApico: false,
            serviceName: '',
            jsonSchema: "{\n}",
            headers: null as Header[] | null,
            envToUrlMap: {} as EnvToUrlMap,
            env: '',
            dropDownEnv: [] as EnvType[],
            isHistory: false,
        } as NodeInfo,
        isValidationSchemeErr: false,

        defaultExpandedKeys: [] as String[],
        isMouseInTree: false,

        selectedAction: '',
        servicesActionList: wrapWithTooltip(SERVICE_ACTIONS_LIST),
        methodsActionList: METHODS_ACTIONS_LIST,
        addingActionList: ADDING_ACTIONS_LIST,
        methodTypes: METHODS_TYPE,

        selectedEnv: null as { label: string, key: string, url: string } | null,
        history: [] as History[],
        selectedNodeInfoHistory: [] as NodeInfo[],
        selectedNodeInfoHistoryCurrentIndex: 0,
        selectedCustomRelease: '',
    }),

    getters: {
        getTreeData: (state) => state.treeData,
        getSelectedNodeInfo: (state) => state.selectedNodeInfo,
        getSelectedMethodName: (state) => state.selectedNodeInfo.methodName,
        getIsValidationSchemeErr: (state) => state.isValidationSchemeErr,
        getSelectedAction: (state) => state.selectedAction,
        getServicesActionList: (state) => state.servicesActionList,
        getMethodsActionList: (state) => state.methodsActionList,
        getSelectedEnv: (state) => state.selectedEnv,
        getUrl: (state) => {
            if (state.selectedEnv?.key && state.selectedNodeInfo?.envToUrlMap) {
                return state.selectedNodeInfo.envToUrlMap[state.selectedEnv.key];
            }
        },
        getMethodType: (state) => state.methodTypes,
    },

    actions: {
        setSelectedNodeInfoHistoryCurrentIndex(index: number) {
            console.log('index', index)
            this.selectedNodeInfoHistoryCurrentIndex = index
        },

        setSelectedEnv(env: null | {
            label: string,
            key: string,
            url: string
        }, notification: ReturnType<typeof useNotification>) {
            if (env == null) {
                this.selectedEnv = null
                this.selectedNodeInfo.env = ''
                return
            }

            this.selectedEnv = env;
            this.selectedNodeInfo.env = env.key

            UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                new UpdateRepository({
                    Env: env.key,
                })
            ).then(() => {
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
                })
            })
        },

        fetchFavouriteServices(notification: ReturnType<typeof useNotification>) {
            GetFavouriteServices().then(result => {
                console.log('getfauvouriteservices success', result)
                if (result === null) {
                    this.treeData = []
                    return
                }
                this.treeData = [...result].sort((a, b) => a.Name.localeCompare(b.Name)).map((service, serviceIndex) => {
                    this.defaultExpandedKeys.push(service.Name)
                    return {
                        key: service.Name,
                        label: service.Name,
                        suffix: () =>
                            h(TreeActionsButton, {
                                serviceName: service.Name,
                                onClick: (e: any) => {
                                    console.log("Custom button clicked for Node 1", e);
                                },
                            }, {
                                default: () =>
                                    h(NIcon, {color: "#404043"}, {
                                        default: () => h(MoreHorizontal32Filled),
                                    }),
                            }),
                        children: service.Methods.sort((a, b) => a.Name.localeCompare(b.Name)).map((method, methodIndex) => {
                            return {
                                key: service.Name + method.Name,
                                label: method.Name,
                                nodeInfo: {
                                    serviceIndex: serviceIndex,
                                    methodIndex: methodIndex,
                                    methodName: method.Name,
                                    methodType: method.MethodType,
                                    isApico: method.IsApico,
                                    jsonSchema: method.JsonSchema,
                                    envToUrlMap: {
                                        local: method.Url?.local || null,
                                        staging: method.Url?.staging || null,
                                        prod: method.Url?.prod || null,
                                    } as EnvToUrlMap,
                                    serviceName: service.Name,
                                    headers: method.Headers,
                                    fieldsInfo: Object.fromEntries(
                                        Object.entries(method.FieldsInfo || {}).map(([key, value]) => [
                                            key,
                                            {
                                                suggestValues: value.suggest_values,
                                                description: value.suggest_values.description
                                            },
                                        ])
                                    ),
                                    env: method.Env ?? '',
                                    isHistory: false,
                                    dropDownEnv: ENV_LIST,
                                },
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

        setSelectedNodeInfo(selectedNodeInfo: NodeInfo) {
            this.selectedNodeInfo = selectedNodeInfo
        },

        setSelectedNodeInfoFromHistory(selectedNodeInfo: NodeInfo) {
            this.selectedNodeInfo = selectedNodeInfo
        },

        pushSelectedNodeInfoHistory(selectedNodeInfo: NodeInfo) {
            this.selectedNodeInfoHistory.push(selectedNodeInfo);

            if (this.selectedNodeInfoHistory.length > 20) {
                this.selectedNodeInfoHistory.shift();
            }

            this.selectedNodeInfoHistoryCurrentIndex = this.selectedNodeInfoHistory.length - 1;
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
                    this.deleteService(serviceName, showDialog, notification)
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
                    const isApico = ref(false)
                    showDialog({
                        type: 'info',
                        title: 'Add new brief method',
                        content: () => h('div', {
                            style: {
                                display: 'flex',
                                flexDirection: 'column',
                                alignItems: 'flex-start',
                                gap: '8px',
                            }
                        }, [
                            h(NCheckbox, {
                                label: 'Is apico',
                                checked: isApico.value,
                                onChange: (value) => {
                                    isApico.value = value
                                }
                            }),
                            h(NInput, {
                                type: 'text',
                                placeholder: 'Enter method name',
                                value: val.value,
                                onInput: (value) => {
                                    val.value = value
                                    console.log('value', value)
                                }
                            }),
                        ]),
                        positiveText: 'Add',
                        onPositiveClick: () => {
                            console.log('add custom handler', serviceName, val.value)
                            AddCustomHandlerToService(serviceName, val.value, "POST", isApico.value).then(() => {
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
                        onAfterEnter: () => {
                            this.isMouseInTree = true
                        }
                    })
                    break
                default:
                    this.selectedAction = ''
            }
        },
        handleSelectedMethodAction(key: string,
                                   serviceName: string,
                                   methodName: string,
                                   showDialog: ReturnType<typeof dialogWrap>,
                                   notification: ReturnType<typeof useNotification>) {
            switch (key) {
                case ACTION_DELETE:
                    this.deleteMethod(methodName, showDialog, notification)
                    break
                case ACTION_SYNC:
                    this.syncJSONForMethod(serviceName, methodName, notification)
                    break
                default:
                    this.selectedAction = ''
            }
        },
        handleSelectedAddingAction(key: string,
                                   serviceName: string,
                                   methodName: string,
                                   showDialog: ReturnType<typeof dialogWrap>,
                                   notification: ReturnType<typeof useNotification>) {
            switch (key) {
                case ACTION_ADD_SERVICE:
                    const val = ref('')
                    showDialog({
                        type: 'info',
                        title: 'Add new service',
                        content: () => h(NInput, {
                            type: 'text',
                            placeholder: 'Enter "service_name/handler"',
                            value: val.value,
                            onInput: (value) => {
                                val.value = value
                                console.log('value', value)
                            },
                            style: {
                                width: '400px'
                            }
                        }),
                        positiveText: 'Add',
                        onPositiveClick: () => {
                            console.log('add custom service', val.value)
                            CreateCustomService(val.value).then(() => {
                                this.fetchFavouriteServices(notification)
                            }).catch(error => {
                                notification.error({
                                    title: 'Add custom service',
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
                        onAfterEnter: () => {
                            this.isMouseInTree = true
                        }
                    })
                    break
                case ACTION_IMPORT_FROM_CURL:
                    const curlVal = ref('')
                    showDialog({
                        type: 'info',
                        title: 'Add new service',
                        content: () => h(NInput, {
                            type: "textarea",
                            size: "small",
                            autosize: {
                                minRows: 3,
                                maxRows: 20,
                            },
                            placeholder: 'Enter cURL query',
                            value: curlVal.value,
                            onInput: (value) => {
                                curlVal.value = value
                            },
                            style: {
                                width: '400px'
                            }
                        }),
                        positiveText: 'Add',
                        onPositiveClick: () => {
                            console.log('add cURL service', curlVal.value)
                            CreateFavouriteServiceFromCURL(curlVal.value).then(() => {
                                this.fetchFavouriteServices(notification)
                            }).catch(error => {
                                notification.error({
                                    title: 'Add cURL service',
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
                        onAfterEnter: () => {
                            this.isMouseInTree = true
                        }
                    })
                    break
            }
        },

        updateHeader(index: number, key: 'name' | 'value', newValue: string, notification: ReturnType<typeof useNotification>) {
            console.log('HERE')
            if (this.selectedNodeInfo.headers) {
                this.selectedNodeInfo.headers[index][key] = newValue;
                UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                    new UpdateRepository({
                        Headers: this.selectedNodeInfo.headers
                    })
                ).then(() => {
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
                    })
                })
            }
        },

        deleteHeader(index: number, notification: ReturnType<typeof useNotification>) {
            if (this.selectedNodeInfo.headers) {
                this.selectedNodeInfo.headers.splice(index, 1)
                UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                    new UpdateRepository({
                        Headers: this.selectedNodeInfo.headers
                    })
                ).then(() => {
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
                    })
                })
            }
        },

        addHeader() {
            if (this.selectedNodeInfo.headers) {
                this.selectedNodeInfo.headers.push({name: '', value: ''})
            }
        },

        setSelectedJsonSchema(newJsonSchema: string, notification: ReturnType<typeof useNotification>) {
            UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                new UpdateRepository({
                    JsonSchema: newJsonSchema
                })
            ).then().catch(error => {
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
            if (this.selectedEnv?.key && this.selectedNodeInfo?.envToUrlMap) {
                this.selectedNodeInfo.envToUrlMap[this.selectedEnv.key] = url;
            }
        },

        updateUrl(url: string) {
            if (this.selectedEnv?.key && this.selectedNodeInfo?.envToUrlMap) {
                this.selectedNodeInfo.envToUrlMap[this.selectedEnv.key] = url;
            }
        },

        updateFavouriteService(url: string, env: string, notification: ReturnType<typeof useNotification>) {
            UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                new UpdateRepository({
                    Url: new models.Url({
                        ...(env === LOCAL && {local: url}),
                        ...(env === STAGING && {staging: url}),
                        ...(env === PROD && {prod: url}),
                    })
                })
            ).then().catch(error => {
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
            });
        },

        async fetchServiceStoreToPort(notification: ReturnType<typeof useNotification>): Promise<string> {
            return GetServiceNameToPortMap().then((result) => {
                return result[this.selectedNodeInfo.serviceName] || ''
            }).catch(error => {
                notification.warning({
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
            return UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                new UpdateRepository({
                    MethodName: newMethodName
                })
            ).then(() => {
                this.selectedNodeInfo.methodName = newMethodName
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

        updateMethodType(newMethodType: string, notification: ReturnType<typeof useNotification>) {
            this.selectedNodeInfo.methodType = newMethodType
            UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                new UpdateRepository({
                    MethodType: newMethodType,
                })
            ).then(() => {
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
                },
                onAfterEnter: () => {
                    this.isMouseInTree = true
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
                            title: `Delete
                            ${methodName} from favourite method`,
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
                },
                onAfterEnter: () => {
                    this.isMouseInTree = true
                }
            })
        },

        syncJSONForMethod(serviceName: string, methodName: string,
                          notification: ReturnType<typeof useNotification>) {
            SyncJsonSchemaForMethod(serviceName, methodName)
                .then((result) => {
                    this.selectedNodeInfo.jsonSchema = result
                    useDebounceFn(() => {
                        this.fetchFavouriteServices(notification)
                    }, 300)()
                })
                .catch(error => {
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
                });
        },

        setIsMouseInTree(isMouseInTree: boolean) {
            this.isMouseInTree = isMouseInTree
        },

        async updateUrlQuery(notification: ReturnType<typeof useNotification>) {
            try {
                if (!this.getSelectedEnv) return;

                const s = this.selectedNodeInfo.serviceName || '';
                const e = this.getSelectedEnv.key;
                const defs = [LOCAL, PROD, STAGING];

                const methodPathDelimiter = this.selectedNodeInfo.isApico || this.selectedNodeInfo.methodName == '_info' ? '' : '/';
                const selectedService = s && !defs.includes(e) ? `${s}-${e}` : s;
                const selectedMethodName = this.selectedNodeInfo.methodName
                    ? `${this.selectedNodeInfo.methodName}${methodPathDelimiter}`
                    : '';
                let url: string = '';

                // Try to get the URL from the stored environment mapping
                const envKey = this.getSelectedEnv.key;
                const nullableUrl = envKey && this.selectedNodeInfo?.envToUrlMap?.[envKey];

                if (nullableUrl != null) {
                    this.setUrl(nullableUrl);
                    return;
                }

                // Build the URL based on the selected environment
                if (this.getSelectedEnv.key === LOCAL) {
                    let servicePort = await this.fetchServiceStoreToPort(notification);
                    servicePort = servicePort === '' ? '' : servicePort + '/';
                    url = `${this.getSelectedEnv.url}${servicePort}${selectedMethodName}`;
                } else {
                    url = `${this.getSelectedEnv.url}service-${selectedService}/${selectedMethodName}`;
                }

                // костыль для рм
                if (this.selectedNodeInfo.serviceName == RESOURCE_MANAGER_SERVICE_NAME) {
                    url = `${RESOURCE_MANAGER_DOMAIN}${selectedMethodName}`
                }

                this.setUrl(url);
            } catch (error) {
                const errorMsg = error instanceof Error ? error.message : String(error);

                notification.error({
                    title: 'update url query',
                    content: () => h(NotificationError, {errorMsg}),
                    meta: Now(),
                    keepAliveOnHover: true,
                    closable: true,
                });
            }
        },

        async setDefaultUrlQuery(notification: ReturnType<typeof useNotification>) {
            try {
                if (!this.getSelectedEnv) return;

                const s = this.selectedNodeInfo.serviceName || '';
                const e = this.getSelectedEnv.key;
                const defs = [LOCAL, PROD, STAGING];

                const methodPathDelimiter = this.selectedNodeInfo.isApico || this.selectedNodeInfo.methodName == '_info' ? '' : '/';
                const selectedService = s && !defs.includes(e) ? `${s}-${e}` : s;
                const selectedMethodName = this.selectedNodeInfo.methodName
                    ? `${this.selectedNodeInfo.methodName}${methodPathDelimiter}`
                    : '';
                let url: string = '';

                // Build the default URL based on the selected environment
                if (this.getSelectedEnv.key === LOCAL) {
                    let servicePort = await this.fetchServiceStoreToPort(notification);
                    servicePort = servicePort === '' ? '' : servicePort + '/';
                    url = `${this.getSelectedEnv.url}${servicePort}${selectedMethodName}`;
                } else {
                    url = `${this.getSelectedEnv.url}service-${selectedService}/${selectedMethodName}`;
                }

                // костыль для рм
                if (this.selectedNodeInfo.serviceName == RESOURCE_MANAGER_SERVICE_NAME) {
                    url = `${RESOURCE_MANAGER_DOMAIN}${selectedMethodName}`
                }

                this.setUrl(url);
            } catch (error) {
                const errorMsg = error instanceof Error ? error.message : String(error);

                notification.error({
                    title: 'set default url query ',
                    content: () => h(NotificationError, {errorMsg}),
                    meta: Now(),
                    keepAliveOnHover: true,
                    closable: true,
                });
            }
        },

        generateCurl(env: string, notification: ReturnType<typeof useNotification>) {
            GenerateCurlToClipboard(env,
                this.selectedNodeInfo.serviceName,
                this.selectedNodeInfo.methodName,
                this.selectedNodeInfo.jsonSchema,
                this.selectedNodeInfo.headers ?? [],
                this.selectedNodeInfo.isApico
            ).then().catch(error => {
                notification.error({
                    title: 'generate cURL to clipboard',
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

        fetchHistory(notification: ReturnType<typeof useNotification>) {
            GetHistory().then((res) => {
                this.history = res.map((i) => {
                    const hist: History = {
                        id: i.ID,
                        methodName: i.MethodName,
                        serviceName: i.ServiceName,
                        jsonSchema: i.JsonSchema,
                        headers: i.Headers,
                        methodType: i.MethodType,
                        isApico: i.IsApico,
                        fieldsInfo: Object.fromEntries(
                            Object.entries(i.FieldsInfo || {}).map(([key, value]) => [
                                key,
                                {suggestValues: value.suggest_values},
                            ])
                        ),
                        createdAt: i.CreatedAt,
                        env: i.Env,
                        url: i.Url,
                        responseJsonSchema: i.ResponseJsonShema,
                        responseStatusCode: i.StatusCode,
                        responseTime: i.ResponseTime,
                        dropDownEnv: [],
                    };
                    return hist;
                });
            }).catch(error => {
                notification.error({
                    title: 'fetch history',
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

        fetchCustomReleasesInfo(notification: ReturnType<typeof useNotification>) {
            GetDeployedReleases(this.selectedNodeInfo.serviceName, STAGING).then(res => {
                console.log('fetchCustomReleasesInfo', res);
                const stagingEnv = this.selectedNodeInfo.dropDownEnv.find((method: any) => method.key === STAGING)
                if (stagingEnv && res.length > 0) {
                    stagingEnv.children = [
                        {
                            label: 'Stg',
                            key: 'staging',
                            url: 'http://staging.k.avito.ru/'
                        },
                        ...res.map(i => ({
                            label: i.Name,
                            key: i.Name,
                            url: `http://staging.k.avito.ru/`
                        }))
                    ]
                } else if (stagingEnv) {
                    stagingEnv.children = undefined
                }
            }).catch(error => {
                notification.error({
                    title: 'fetch history',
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
    },
})
