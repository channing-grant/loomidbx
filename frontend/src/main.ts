import Aura from '@primeuix/themes/aura';
import { createPinia } from "pinia";
import "primeicons/primeicons.css";
import PrimeVue from "primevue/config";
import ToastService from "primevue/toastservice";
import { createApp } from "vue";
import VNetworkGraph from "v-network-graph";
import "v-network-graph/lib/style.css";
import App from "./App.vue";
import "./assets/main.css";
import router from "./router";

const app = createApp(App);
app.use(VNetworkGraph);
app.use(PrimeVue, {
    theme: {
        preset: Aura
    }
});
app.use(createPinia());
app.use(router);
app.use(PrimeVue);
app.use(ToastService);
app.mount("#app");
