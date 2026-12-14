from pathlib import Path
import ctypes as c,os,shutil,subprocess,time,psutil,sys
u=c.windll.user32
root=Path(__file__).resolve().parent.parent
p=root/'.work'/('portable-'+str(time.time_ns()))
p.mkdir();app=p/'Prism.exe';shutil.copy2(root/'Prism.exe',app)
si=subprocess.STARTUPINFO();si.dwFlags|=subprocess.STARTF_USESHOWWINDOW;si.wShowWindow=0
proc=subprocess.Popen([str(app),'--hidden'],cwd=p,startupinfo=si,creationflags=subprocess.CREATE_NO_WINDOW)
ps=psutil.Process(proc.pid);items=[]
@c.WINFUNCTYPE(c.c_bool,c.c_void_p,c.c_void_p)
def got(hwnd,_):
 pid=c.c_uint();u.GetWindowThreadProcessId(hwnd,c.byref(pid))
 if pid.value==proc.pid:
  title=c.create_unicode_buffer(255);u.GetWindowTextW(hwnd,title,255)
  if title.value.startswith('Prism'):items.append(hwnd)
 return True
try:
 for _ in range(65):
  time.sleep(.08);u.EnumWindows(got,0)
  if items or proc.poll()!=None:break
 assert items, ('no window',proc.poll());h=items[0];assert not u.IsWindowVisible(h)
 def key(ch):
  code=ord(ch);scan=u.MapVirtualKeyW(code,0)<<16;u.PostMessageW(h,256,code,scan|1);time.sleep(.14);u.PostMessageW(h,257,code,scan|0xc0000001);time.sleep(.12)
 def sample(tag):
  time.sleep(.8);cpu=ps.cpu_percent(2.2);m=ps.memory_info();print(tag,'one_core_pct',cpu,'rss_MiB',round(m.rss/2**20,1),'private_MiB',round(m.private/2**20,1),'IO_write',ps.io_counters().write_bytes,flush=True)
 time.sleep(2.4);sample('idle');
 if '--check' in sys.argv:
  key('L');key('Q');key('Q');key('L')
  key(' ');sample('playing')
  def bounds():
   r=(c.c_long*4)();u.GetWindowRect(h,c.byref(r));return tuple(r)
  orig=bounds();key('F');time.sleep(.3);full=bounds()
  print('dimensions',orig,full,flush=True);assert full!=orig and not u.IsWindowVisible(h)
  def verify_bounds(target,tag):
   deadline=time.monotonic()+2
   while bounds()!=target and time.monotonic()<deadline:time.sleep(.02)
   print(tag,bounds(), 'visible',u.IsWindowVisible(h),flush=True)
   assert bounds()==target and not u.IsWindowVisible(h)
  key('E');key(chr(27));verify_bounds(full,'close EQ')
  time.sleep(3.6);sample('immersive')
  key(chr(27));verify_bounds(orig,'restore after idle')
  for tag in range(3):
   key('F');verify_bounds(full,'full')
   key('E');key('E');key(chr(27));verify_bounds(orig,'restore')
  key(' ');time.sleep(1.45);sample('paused')
 u.PostMessageW(h,16,0,0);assert proc.wait(timeout=5)==0
 print('portable',app.stat().st_size,os.listdir(p));assert os.listdir(p)==['Prism.exe']
finally:
 if proc.poll() is None:proc.terminate();proc.wait()
