import {createRouter, createWebHashHistory} from 'vue-router';
import {Postman, Login} from "../pages";


const routes = [
    {
        path: '/',
        name: 'login',
        component: Login,
    },
    {
        path: '/postman',
        name: 'postman',
        component: Postman,
    },
];

const router = createRouter({
    history: createWebHashHistory(),
    routes,
});


export default router;
