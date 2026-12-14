from PIL import Image,ImageDraw
im=Image.new('RGBA',(1024,1024));d=ImageDraw.Draw(im)
d.rounded_rectangle((24,24,999,999),218,(22,20,22),outline=(102,89,73),width=12)
for i,c in enumerate(['#f4cf9d','#d2a56e','#f6deba','#fcf9f3']):
    r=362-80*i
    d.arc((512-r,500-r,512+r,500+r),142-13*i,438-18*i,fill=c,width=59)
im.save('tools/prism.ico',sizes=[(n,n) for n in [16,24,32,48,64,128,256]])
