import {defineStore} from 'pinia'
import {GetTopicsList, CreateFavouriteBus, GetTopicInfo} from "../../wailsjs/go/bus_manager/Service";
import {useNotification} from "naive-ui";
import {h} from "vue";
import NotificationError from "../components/http/NotificationError.vue";
import {Now} from "@/helpers/utils";
import {models} from "../../wailsjs/go/models";


export interface BusInfo {
    busType: string;
    topicName: string;
    description?: string;
    isFavourite: boolean;
    schema: string;
    owner: string;
    producers: string[];
    consumers: string[];
}

export const useDatabusStore = defineStore('databusStore', {
    state: () => ({
        topicNameToBusInfo: {} as {[key: string]: BusInfo},
        selectedBusInfo: null as BusInfo | null,
        selectedTopicName: '',
    }),

    getters: {
        getTopicList: (state) => state.topicNameToBusInfo,
        getSelectedTopic: (state) => state.selectedBusInfo,
        getTopicSchema: (state) => state.topicNameToBusInfo[state.selectedTopicName]?.schema ?? '',
        getConsumers: (state) => state.topicNameToBusInfo[state.selectedTopicName]?.consumers ?? [] as string[],
        getProducers: (state) => state.topicNameToBusInfo[state.selectedTopicName]?.producers ?? [] as string[],
    },

    actions: {
        fetchTopicsList(notification: ReturnType<typeof useNotification>) {
            GetTopicsList().then(result => {
                console.log('get topic list', result)
                this.topicNameToBusInfo = result.reduce((acc, topic) => {
                    acc[topic.TopicName] = {
                        busType: topic.BusType,
                        topicName: topic.TopicName,
                        description: topic.Description,
                        isFavourite: topic.IsFavourite,
                        schema: '{}',
                        owner: '',
                        producers: [] as string[],
                        consumers: [] as string[],
                    } as BusInfo
                    return acc
                }, {} as {[key: string]: BusInfo});
            }).catch(error => {
                notification.error({
                    title: 'Fetch topic list',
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

        fetchTopicInfo(topicName: string, notification: ReturnType<typeof useNotification>) {
            console.log('get topic info', topicName)
            return GetTopicInfo(topicName).then(result => {
                console.log()
                this.topicNameToBusInfo[topicName].schema = result.Schema
                this.topicNameToBusInfo[topicName].owner = result.Owner?.ServiceName  ?? ''
                this.topicNameToBusInfo[topicName].consumers = result.Consumers?.map(item=>item.ServiceName)
                this.topicNameToBusInfo[topicName].producers = result.Producers?.map(item=>item.ServiceName)
                this.selectedTopicName = topicName
                console.log('get topic info', this.topicNameToBusInfo[topicName])
            }).catch(error => {
                notification.error({
                    title: 'Fetch topic info',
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

        setSelectedBusInfo(busInfo: BusInfo, notification: ReturnType<typeof useNotification>) {
            // добавляем в избранное
            console.log('busInfo', busInfo, 'this.topicNameToBusInfo', this.topicNameToBusInfo)
            if (!this.topicNameToBusInfo[busInfo.topicName].isFavourite) {
                return CreateFavouriteBus(new models.BusInfo({
                    BusType: busInfo.busType,
                    TopicName: busInfo.topicName,
                    Description: busInfo.description,
                    IsFavourite: busInfo.isFavourite,
                })).then(() => {
                    busInfo.isFavourite = true
                    this.selectedBusInfo = busInfo
                    this.topicNameToBusInfo[busInfo.topicName] = busInfo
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

        unFavouriteCurrentTopic(topicName: string) {
            this.topicNameToBusInfo[topicName].isFavourite = false
        },
    }
})
