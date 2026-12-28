import {createApp} from 'vue/dist/vue.esm-browser.prod.js'
const api=window.go.main.App
createApp({
 data:()=>({modes:{local:'仅本机',lan:'局域网',remote:'独立网关'},hints:{local:'只允许本机访问，适合首次测试。',lan:'HTTP 明文传输，仅在可信网络使用。',remote:'网关可读取请求和回复，请使用可信的服务器。'},fields:{Base:'接口地址 · Base URL',Model:'模型名称',Key:'访问密钥 · API Key'},s:{Status:'未分享'},model:'',models:[],mode:'local',ips:[],ip:'',url:'',token:'',busy:false,error:'',answer:'',prompt:'',sending:false,loading:false,copied:''}),
 computed:{ready(){return this.s.Status==='分享中'},active(){return !!this.s.Key}},
 mounted(){
 window.runtime.EventsOn('answer',part=>{this.answer+=part;this.$nextTick(()=>this.$refs.output.scrollTop=this.$refs.output.scrollHeight)})
 api.State().then(s=>{if(s.Status && document.querySelectorAll('button').length>=8)api.Ready()});this.refresh();setInterval(async()=>{this.s=await api.State()},700)
 },
 methods:{
 async refresh(){this.loading=true;this.error=''
 try{this.ips=await api.Addresses();this.ip=this.ips[0]||'';this.models=await api.Models();this.model=this.models.find(m=>m==='lfm3-omni:latest')||this.models[0]||'';if(!this.model)this.error='未发现本地模型，请在 Ollama 下载模型。'}catch(e){this.error=String(e)}finally{this.loading=false}},
 async toggle(){this.error='';this.busy=true
 try{if(this.active)await api.Stop();else await api.Start(this.model,this.mode,this.mode==='lan'?this.ip:this.url,this.token)
 this.s=await api.State();this.answer=''}catch(e){this.error=String(e)}finally{this.busy=false}},
 async copy(k){try{await window.runtime.ClipboardSetText(this.s[k]);this.copied=k;setTimeout(()=>this.copied='',1300)}catch(e){this.error=String(e)}},
 async test(){if(this.sending){await api.Cancel();return}
 this.sending=true;this.answer='';this.error=''
 try{await api.Test(this.prompt)}catch(e){if(!String(e).includes('context canceled'))this.error=String(e)}finally{this.sending=false}}
 }
}).mount('#app')
