import {defineStore} from 'pinia'
import {CreateCustomService, CreateFavouriteServiceFromCURL,} from "../../wailsjs/go/http_manager/Service";

import {
    DeleteBusFromFavourites,
    GetFavouriteBus,
    ProduceBusMessages,
    UpdateFavouriteBus,
} from "../../wailsjs/go/bus_manager/Service";

import {NIcon, NInput, TreeOption, useNotification} from "naive-ui";
import {h, ref, shallowRef} from "vue";
import {MoreHorizontal32Filled} from '@vicons/fluent'
import NotificationError from "../components/http/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {useDatabusStore} from "@/store/databus";
import TreeBusActionsButton from "@/components/bus/TreeBusActionsButton.vue"
import {
    ACTION_ADD_SERVICE,
    ACTION_DELETE,
    ACTION_IMPORT_FROM_CURL,
    BUS_ACTIONS_LIST,
    BUS_TYPE_DATABUS,
    ENV_LIST,
} from "@/constant/constant";
import {dto, models} from "../../wailsjs/go/models";
import dialogWrap from "@/helpers/dialog_wrap";

export interface DatabusNodeInfo {
    topicName: string;
    jsonSchema: string;
    description: string;
    owner: string;
    consumers: string[];
    producers: string[];
    env: string;
    databusProduceMessages: DatabusProduceMessage[];
}

export interface TreeNodeOptionsWithDatabusNodeInfo extends TreeOption {
    nodeInfo?: DatabusNodeInfo;
}

export interface DatabusProduceMessage {
    key?: string;
    message?: string;
}

export const useFavouriteDatabusStore = defineStore('favouriteDatabusStore', {
    state: () => ({
        treeData: shallowRef([] as TreeNodeOptionsWithDatabusNodeInfo[]),
        selectedNodeInfo: {
            topicName: '',
            jsonSchema: "{\n}",
            description: '',
            owner: '',
            consumers: [] as string[],
            producers: [] as string[],
            env: '',
            databusProduceMessages: [] as DatabusProduceMessage[],
        } as DatabusNodeInfo,

        topicsActionList: BUS_ACTIONS_LIST,
        selectedAction: '',

        defaultExpandedKeys: [] as String[],
        isMouseInTree: false,

        selectedEnv: null as { label: string, key: string, url: string } | null,
        env: ENV_LIST,
        lastRouterNode: '',
    }),

    getters: {
        getTreeData: (state) => state.treeData,
        getSelectedNodeInfo: (state) => state.selectedNodeInfo,
        getSelectedTopicName: (state) => state.selectedNodeInfo.topicName,
        getSelectedEnv: (state) => state.selectedEnv,
        getEnv: (state) => state.env,
        getDatabusProduceMessages: (state) => state.selectedNodeInfo.databusProduceMessages,
        getConsumers: (state) => state.selectedNodeInfo?.consumers ?? [] as string[],
        getProducers: (state) => state.selectedNodeInfo?.producers ?? [] as string[],
    },

    actions: {
        // setSelectedNodeInfoHistoryCurrentIndex(index: number) {
        //     console.log('index', index)
        //     this.selectedNodeInfoHistoryCurrentIndex = index
        // },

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

            UpdateFavouriteBus(this.selectedNodeInfo.topicName, BUS_TYPE_DATABUS,
                new dto.UpdateBus({
                    Env: env.key,
                })
            ).then(() => {
            }).catch(error => {
                notification.error({
                    title: 'Update favourite databus',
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

        fetchFavouriteBus(busType: string, notification: ReturnType<typeof useNotification>) {
            GetFavouriteBus(busType).then(result => {
                if (result === null) {
                    this.treeData = []
                    return
                }
                this.treeData = [...result].map((busInfo, busIndex) => {
                    this.defaultExpandedKeys.push(busInfo.TopicName)
                    return {
                        key: busInfo.TopicName,
                        label: busInfo.TopicName,
                        nodeInfo: {
                            topicName: busInfo.TopicName,
                            jsonSchema: busInfo.Schema,
                            description: busInfo.Description ?? '',
                            owner: busInfo.Owner ?? '',
                            consumers: busInfo.Consumers,
                            producers: busInfo.Producers,
                            env: '',
                            databusProduceMessages: [{key: '', message: busInfo.Schema}],
                        },
                        suffix: () =>
                            h(TreeBusActionsButton, {
                                busType: busType,
                                topicName: busInfo.TopicName,
                                onClick: (e: any) => {
                                },
                            }, {
                                default: () =>
                                    h(NIcon, {color: "#404043"}, {
                                        default: () => h(MoreHorizontal32Filled),
                                    }),
                            }),
                    }
                })
            }).catch(error => {
                notification.error({
                    title: 'Fetch favourite databus',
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

        setSelectedNodeInfo(selectedNodeInfo: DatabusNodeInfo) {
            this.selectedNodeInfo = selectedNodeInfo
        },

        handleSelectedBusTopicAction(key: string,
                                     busType: string,
                                     topicName: string,
                                     showDialog: ReturnType<typeof dialogWrap>,
                                     notification: ReturnType<typeof useNotification>) {
            this.selectedAction = key

            switch (key) {
                case ACTION_DELETE:
                    this.deleteTopic(busType, topicName, showDialog, notification)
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
                                this.fetchFavouriteBus(BUS_TYPE_DATABUS, notification)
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
                                this.fetchFavouriteBus(BUS_TYPE_DATABUS, notification)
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

        // updateHeader(index: number, key: 'name' | 'value', newValue: string, notification: ReturnType<typeof useNotification>) {
        //     console.log('HERE')
        //     if (this.selectedNodeInfo.headers) {
        //         this.selectedNodeInfo.headers[index][key] = newValue;
        //         UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
        //             new UpdateRepository({
        //                 Headers: this.selectedNodeInfo.headers
        //             })
        //         ).then(() => {
        //         }).catch(error => {
        //             notification.error({
        //                 title: 'Update favourite service',
        //                 content: () =>
        //                     h(NotificationError, {
        //                         error: error,
        //                     }),
        //                 meta: Now(),
        //                 keepAliveOnHover: true,
        //                 closable: true,
        //             })
        //         })
        //     }
        // },

        // deleteHeader(index: number, notification: ReturnType<typeof useNotification>) {
        //     if (this.selectedNodeInfo.headers) {
        //         this.selectedNodeInfo.headers.splice(index, 1)
        //         UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
        //             new UpdateRepository({
        //                 Headers: this.selectedNodeInfo.headers
        //             })
        //         ).then(() => {
        //         }).catch(error => {
        //             notification.error({
        //                 title: 'Update favourite service',
        //                 content: () =>
        //                     h(NotificationError, {
        //                         error: error,
        //                     }),
        //                 meta: Now(),
        //                 keepAliveOnHover: true,
        //                 closable: true,
        //             })
        //         })
        //     }
        // },

        // addHeader() {
        //     if (this.selectedNodeInfo.headers) {
        //         this.selectedNodeInfo.headers.push({name: '', value: ''})
        //     }
        // },

        // setSelectedJsonSchema(newJsonSchema: string, notification: ReturnType<typeof useNotification>) {
        //     UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
        //         new UpdateRepository({
        //             JsonSchema: newJsonSchema
        //         })
        //     ).then().catch(error => {
        //         notification.error({
        //             title: 'Update favourite service',
        //             content: () =>
        //                 h(NotificationError, {
        //                     error: error,
        //                 }),
        //             meta: Now(),
        //             keepAliveOnHover: true,
        //             closable: true,
        //         })
        //     })
        // },

        // updateFavouriteDatabus(topicName: string, notification: ReturnType<typeof useNotification>) {
        //     UpdateFavouriteBus(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
        //         new UpdateRepository({
        //             Url: new models.Url({
        //                 ...(env === LOCAL && {local: url}),
        //                 ...(env === STAGING && {staging: url}),
        //                 ...(env === PROD && {prod: url}),
        //             })
        //         })
        //     ).then().catch(error => {
        //         notification.error({
        //             title: 'Update favourite service',
        //             content: () =>
        //                 h(NotificationError, {
        //                     error: error,
        //                 }),
        //             meta: Now(),
        //             keepAliveOnHover: true,
        //             closable: true,
        //         });
        //     });
        // },


        deleteTopic(busType: string, topicName: string,
                    showDialog: ReturnType<typeof dialogWrap>,
                    notification: ReturnType<typeof useNotification>) {
            showDialog({
                type: 'warning',
                title: 'Confirm',
                content: () => h('div', [
                    h('span', 'Are you sure? The topic '),
                    h('span', {
                        style: {
                            color: '#4B78E6',
                        }
                    }, topicName),
                    h('span', ' will be deleted from collection'),
                ]),
                positiveText: 'Sure',
                negativeText: 'Not Sure',
                onPositiveClick: () => {
                    DeleteBusFromFavourites(busType, topicName).then(() => {
                        const busStore = useDatabusStore()
                        busStore.unFavouriteCurrentTopic(topicName)
                        this.fetchFavouriteBus(busType, notification)
                    }).catch(error => {
                        notification.error({
                            title: 'Delete from favourite bus',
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

        setIsMouseInTree(isMouseInTree: boolean) {
            this.isMouseInTree = isMouseInTree
        },

        updateProduceMessagesKey(index: number, notification: ReturnType<typeof useNotification>, key?: string,) {
            if (this.selectedNodeInfo.databusProduceMessages) {
                this.selectedNodeInfo.databusProduceMessages[index].key = key
                console.log(notification)
                // UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                //     new UpdateRepository({
                //         Headers: this.selectedNodeInfo.headers
                //     })
                // ).then(() => {
                // }).catch(error => {
                //     notification.error({
                //         title: 'Update favourite service',
                //         content: () =>
                //             h(NotificationError, {
                //                 error: error,
                //             }),
                //         meta: Now(),
                //         keepAliveOnHover: true,
                //         closable: true,
                //     })
                // })
            }
        },

        deleteProduceMessage(index: number, notification: ReturnType<typeof useNotification>) {
            if (this.selectedNodeInfo.databusProduceMessages) {
                this.selectedNodeInfo.databusProduceMessages.splice(index, 1)
                // UpdateFavouriteService(this.selectedNodeInfo.serviceName, this.selectedNodeInfo.methodName,
                //     new UpdateRepository({
                //         Headers: this.selectedNodeInfo.headers
                //     })
                // ).then(() => {
                // }).catch(error => {
                //     notification.error({
                //         title: 'Update favourite service',
                //         content: () =>
                //             h(NotificationError, {
                //                 error: error,
                //             }),
                //         meta: Now(),
                //         keepAliveOnHover: true,
                //         closable: true,
                //     })
                // })
            }
        },

        addProduceMessage() {
            this.selectedNodeInfo.databusProduceMessages.push({
                key: '',
                message: this.selectedNodeInfo.jsonSchema
            })
        },

            produceBusMessage(busType: string, notification: ReturnType<typeof useNotification>) {
            console.log(this.selectedNodeInfo.databusProduceMessages)
            return ProduceBusMessages(new models.ProduceInfo({
                Env: this.selectedNodeInfo.env,
                TopicName: this.selectedNodeInfo.topicName,
                Messages: this.selectedNodeInfo.databusProduceMessages.map(i => new models.ProduceMessage({
                    Key: i.key,
                    Payload: i.message
                })),
                StopOnErr: true
            })).then(() => {
                notification.success({
                    title: 'Produce success',
                    content: () =>
                        h(NotificationError, {
                            error: `${this.selectedNodeInfo.databusProduceMessages.length > 1 ? this.selectedNodeInfo.databusProduceMessages.length + ' messages' : '1 message'}`,
                        }),
                    meta: Now(),
                    keepAliveOnHover: true,
                    closable: true,
                })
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
})
