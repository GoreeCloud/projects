import React,{useEffect,useState,useRef} from 'react';
import {createRoot} from 'react-dom/client';
import '@goreecloud/ui/tokens.css';
import './style.css';

type Issue={id:string;title:string;project:string;status:string;priority:string;revision:number};
type Data={mode:string;persistent:boolean;planeConnected:boolean;issues:Issue[];statuses:string[]};
const nav=['Overview','My issues','Inbox','Initiatives','Projects','Roadmap','Cycles','Milestones','Documents','Insights','Release readiness','Automations','Settings'];
async function api<T>(path:string,init?:RequestInit):Promise<T>{
 const response=await fetch(path,{...init,headers:{'Content-Type':'application/json','X-Projects-Preview':'synthetic'},cache:'no-store'});
 if(!response.ok){let error='Request failed ('+response.status+')';try{error=(await response.json()).error||error}catch{}throw Error(error)}
 return response.json() as Promise<T>;
}
function App(){
 const [data,setData]=useState<Data|null>(null),[query,setQuery]=useState(''),[view,setView]=useState('List'),[selected,setSelected]=useState(''),[notice,setNotice]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[menu,setMenu]=useState(false),[theme,setTheme]=useState(matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light');
 const search=useRef<HTMLInputElement>(null),dialog=useRef<HTMLDialogElement>(null);
 const refresh=async()=>{try{setData(await api<Data>('/v1/workspace'));setError('')}catch(e){setError(e instanceof Error?e.message:String(e))}};
 useEffect(()=>{void refresh()},[]);
 useEffect(()=>{document.documentElement.dataset.gcTheme=theme},[theme]);
 useEffect(()=>{const key=(e:KeyboardEvent)=>{if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();search.current?.focus()}};window.addEventListener('keydown',key);return()=>window.removeEventListener('keydown',key)},[]);
 const items=data?.issues.filter(i=>(i.id+' '+i.title).toLowerCase().includes(query.toLowerCase()))||[],active=data?.issues.find(i=>i.id===selected);
 const unavailable=(name:string)=>{setNotice(name+' — not available yet.');setMenu(false)};
 const change=async(i:Issue,status:string)=>{setBusy(true);try{await api('/v1/issues/'+encodeURIComponent(i.id)+'/status',{method:'PATCH',body:JSON.stringify({status,revision:i.revision})});await refresh();setNotice('Synthetic issue updated.')}catch(e){setNotice(String(e));await refresh()}finally{setBusy(false)}};
 const create=async(e:React.FormEvent<HTMLFormElement>)=>{e.preventDefault();const form=e.currentTarget;setBusy(true);try{const i=await api<Issue>('/v1/issues',{method:'POST',body:JSON.stringify(Object.fromEntries(new FormData(form)))});await refresh();setSelected(i.id);setQuery('');form.reset();dialog.current?.close();setNotice('Synthetic issue created.')}catch(e){setNotice(String(e))}finally{setBusy(false)}};
 return <div className="shell">
 <aside className={'sidebar '+(menu?'open':'')}><strong className="wordmark">Projects</strong><small>GoreeCloud · Sandbox</small><button className="primary" onClick={()=>dialog.current?.showModal()}>＋ New issue</button><nav aria-label="Workspace navigation">{nav.map(n=><button key={n} aria-current={n==='Projects'?'page':undefined} onClick={()=>n==='Projects'?(setQuery(''),setMenu(false)):unavailable(n)}>{n}{n!=='Projects'&&<small>·</small>}</button>)}</nav><button className="appearance" onClick={()=>setTheme(theme==='dark'?'light':'dark')}>Appearance: {theme}</button></aside>
 <main><header><button className="mobile" aria-expanded={menu} onClick={()=>setMenu(!menu)}>Menu</button><small>Workspace / Projects</small><button onClick={()=>unavailable('Inbox')}>Inbox</button></header><div className="banner"><b>Synthetic development preview.</b> No Plane connection or persistence. Do not enter real data.</div>
 <section className="heading"><div><small>WORK ITEMS / SANDBOX</small><h1>Projects</h1><p>From backlog to completion.</p></div><button className="primary" onClick={()=>dialog.current?.showModal()}>＋ Issue</button></section>
 <div className="metrics"><span><b>{data?.issues.length??'—'}</b> work items</span><span><b>{data?.issues.filter(i=>i.status==='Completed').length??'—'}</b> completed</span></div>
 <div className="toolbar"><div>{['List','Board','Table','Timeline','Calendar'].map(v=><button key={v} aria-pressed={view===v} onClick={()=>v==='List'||v==='Board'?setView(v):unavailable(v)}>{v}</button>)}</div><div><input ref={search} aria-label="Search work items" placeholder="Search issues · Ctrl K" value={query} onChange={e=>setQuery(e.target.value)}/><button onClick={()=>void refresh()}>Refresh</button></div></div>
 {error?<p role="alert" className="banner">{error}</p>:!data?<p role="status" className="empty">Loading workspace…</p>:<div className={view==='Board'?'board':'list'}>{data.statuses.map(s=><section className="lane" key={s}><h2><span className={'dot '+s.replaceAll(' ','-').toLowerCase()}/>{s}<small>{items.filter(i=>i.status===s).length}</small></h2>{items.filter(i=>i.status===s).map(i=><button className={'issue '+(selected===i.id?'selected':'')} key={i.id} onClick={()=>setSelected(i.id)}><small>{i.id}</small><span>{i.title}</span><small>{i.priority}</small></button>)}{items.every(i=>i.status!==s)&&<p className="empty">No matching issues</p>}</section>)}</div>}
 <p className="feedback" role="status">{notice}</p></main>
 {active&&<aside className="inspector" aria-label="Issue details"><div className="toolbar"><small>{active.id}</small><button onClick={()=>setSelected('')}>Close</button></div><h2>{active.title}</h2><p>Revision {active.revision} · {active.priority} priority</p><label>Status<select disabled={busy} value={active.status} onChange={e=>void change(active,e.target.value)}>{data?.statuses.map(s=><option key={s}>{s}</option>)}</select></label>{['Comments','Attachments','Dependencies'].map(n=><button key={n} onClick={()=>unavailable(n)}>{n}</button>)}<p role="status">{notice}</p></aside>}
 <dialog ref={dialog}><form onSubmit={create}><h2>Create synthetic issue</h2><p>Temporary example data only.</p><label>Title<input name="title" maxLength={160} required/></label><label>Priority<select name="priority" defaultValue="Medium">{['None','Low','Medium','High','Urgent'].map(p=><option key={p}>{p}</option>)}</select></label><p role="status">{notice}</p><div className="toolbar"><button type="button" onClick={()=>dialog.current?.close()}>Cancel</button><button className="primary" disabled={busy||!data}>Create</button></div></form></dialog>
 </div>
}
createRoot(document.getElementById('root')!).render(<App/>);
