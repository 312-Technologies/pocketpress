<script lang="ts">
 import {createPost, listPosts, getPost, listCategories, createCategory, listMedia, uploadMedia, updateMediaAlt, publishPost, schedulePost, type PostFull} from '$lib/api';
 import {markdownElement} from '$lib/markdown';
 type Entry={slug:string,title:string,excerpt:string,locale:string,original?:string,category:{name:string,slug:string},source:string,cover:string,date:string,metadata:Record<string,unknown>,math:number,images:number};
 type Bundle={posts:Entry[],media:{name:string,alt:string,bytes:string}[]};
 let pack=$state<Bundle>(), busy=$state(false), log=$state(''), ready=$state(false);
 let files=new Map<string,string>(), posts=new Map<string,PostFull>(), batch='';
 function check(ok:unknown,reason:string){if(!ok)throw new Error(reason)}
 async function run(work:()=>Promise<void>){
  busy=true;
  try {await work()}catch(e:any){log+='\nStopped: '+e.message+' '+JSON.stringify(e.details??{})}
  finally{busy=false}
 }
 async function load(file:File){
  pack=undefined;ready=false;log='Checking bundle';posts.clear();files.clear();
  check(file.size<32*1024*1024,'File too large');
  const bytes=await file.arrayBuffer();
  batch=Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes))).map(x=>x.toString(16).padStart(2,'0')).join('');
  const input:Bundle=JSON.parse(new TextDecoder().decode(bytes));
  check(input.posts.length>0&&input.posts.length<=100&&input.media.length<=200,'Invalid batch size');
  const slugs=new Set<string>();
  for(const item of input.posts){
   check(/^[a-z0-9-]+$/.test(item.slug)&&!slugs.has(item.slug)&&(!item.original||slugs.has(item.original))&&Number.isFinite(Date.parse(item.date)),'Invalid post '+item.slug);
   slugs.add(item.slug);
   const html=markdownElement(item.source);
   check(html.querySelectorAll('code.language-math').length===item.math&&html.querySelectorAll('img').length===item.images,'Check equations and diagrams in '+item.slug)
  }
  for(let page=1;;page++){
   const result=await listPosts({page,per_page:100,kind:'post'});
   for(const p of result.posts)if(slugs.has(p.slug)){
    const {post}=await getPost(p.id);
    check(post.metadata?.import_batch===batch&&!posts.has(p.slug),'Slug conflict '+p.slug);
    posts.set(p.slug,post);
   }
   if(!result.posts.length||page>=result.meta.total_pages)break;
  }
  pack=input;
  log='Validated '+slugs.size+' posts, '+input.media.length+' images. Already imported: '+posts.size+'.';
 }
 async function prepare(data:Bundle){
  ready=false;
  const categories=new Map((await listCategories()).categories.map(c=>[c.slug,c.id]));
  for(let page=1;;page++){
   const result=await listMedia({page,per_page:100});
   for(const f of result.media) files.set(f.filename,f.url);
   if(!result.media.length||page>=result.meta.total_pages)break;
  }
  const ids=new Map<string,string>();
  for(let i=0;i<data.media.length;i++){
   const m=data.media[i];
   log='Media '+(i+1)+' / '+data.media.length+' · '+m.name;
   check(/^[a-z0-9_-]+\.webp$/.test(m.name),'Invalid image name');
   let image=files.has(m.name)?(await listMedia({search:m.name})).media.find(f=>f.filename===m.name):null;
   if(!image){
    const file=new File([Uint8Array.from(atob(m.bytes),c=>c.charCodeAt(0))],m.name,{type:'image/webp'});
    image=(await uploadMedia(file)).media;
   }
   if(!image.alt&&m.alt)await updateMediaAlt(image.id,m.alt);
   ids.set(m.name,image.id);files.set(m.name,image.url);
  }
  for(const p of data.posts){
   log='Preparing '+p.slug+' · '+posts.size+' / '+data.posts.length;
   if(posts.has(p.slug))continue;
   if(!categories.has(p.category.slug))categories.set(p.category.slug,(await createCategory(p.category)).category.id);
   const source=p.source.replace(/\/bundle-media\/([\w-]+\.webp)/g,(_,name)=>{check(files.has(name),'Missing image '+name);return files.get(name)!});
   const content_json=JSON.stringify({root:{type:'root',version:1,direction:null,format:'',indent:0,children:[{type:'markdown',version:1,source}]}});
   const content_html=markdownElement(source).outerHTML;
   check(ids.has(p.cover),'Missing cover');
   const {post}=await createPost({title:p.title,slug:p.slug,locale:p.locale,excerpt:p.excerpt,content_json,content_html,translate_of:p.original?posts.get(p.original)!.id:undefined,cover_image:ids.get(p.cover),categories:[categories.get(p.category.slug)!],metadata:{...p.metadata,import_batch:batch}});
   posts.set(p.slug,post)
  }
  await verify(data,false);
  ready=true;
 }
 async function verify(data:Bundle,live:boolean){
  let published=0,scheduled=0,drafts=0,linked=0;
  for(const p of data.posts){
   log='Checking '+p.slug;
   const {post}=await getPost(posts.get(p.slug)!.id);
   check(post.slug===p.slug&&post.locale===p.locale&&post.title===p.title&&post.cover_image&&post.metadata?.import_batch===batch&&post.categories.some(c=>c.slug===p.category.slug),'Metadata mismatch');
   check(JSON.parse(post.content_json).root.children[0].source.length>0&&post.content_html.length>100&&!post.content_html.includes('/bundle-media/')&&(post.content_html.match(/class="language-math"/g)??[]).length===p.math&&(post.content_html.match(/<img /g)??[]).length===p.images,'Body mismatch');
   if(p.original){check(post.translations?.some(t=>t.slug===p.original),'Translation mismatch');linked++}
   if(post.status==='scheduled'){check(Date.parse(post.scheduled_for!)===Date.parse(p.date),'Schedule mismatch');scheduled++}
   else if(post.status==='published'){check(Date.parse(p.date)<=Date.now(),'Early publication');published++}
   else {check(!live&&post.status==='draft','Unexpected status');drafts++}
   posts.set(p.slug,post);
  }
  log='Verified '+posts.size+' posts with covers · '+linked+' translations · '+drafts+' drafts · '+published+' published · '+scheduled+' scheduled';
 }
 async function publish(data:Bundle){
  for(const p of data.posts){
   log='Applying dates · '+p.slug;
   const post=posts.get(p.slug)!;
   if(post.status!=='draft')continue;
   const result=Date.parse(p.date)>Date.now()?await schedulePost(post.id,{scheduled_for:p.date}):await publishPost(post.id);
   posts.set(p.slug,result.post)
  }
  await verify(data,true);ready=false;
 }
</script>
<section class="mx-auto max-w-3xl space-y-5 p-8">
 <h1 class="text-xl font-semibold">Import a publication bundle</h1>
 <p>Check translations, covers and release times before publishing. Existing posts with conflicting slugs stop the import.</p>
 <input type="file" accept=".json" disabled={busy} onchange={e=>{const f=e.currentTarget.files?.[0];if(f)void run(()=>load(f))}} />
 <p role="status" class="whitespace-pre-wrap">{log}</p>
 {#if pack}
 <div class="flex gap-4">
 <button class="rounded border p-3" disabled={busy} onclick={()=>run(()=>prepare(pack!))}>Prepare and verify drafts</button>
 <button class="rounded border p-3" disabled={busy||!ready} onclick={()=>run(()=>publish(pack!))}>Publish due posts and schedule the rest</button>
 </div>
 {#each pack.posts as p}
 <p>{p.locale} · {p.title} · {p.date}</p>
 {/each}
 {/if}
</section>
