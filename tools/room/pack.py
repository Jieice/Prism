"""Pack the two Cycles passes. Keep the transparent guard rail strip separate."""
from pathlib import Path
from PIL import Image
import numpy as np
root = Path(__file__).resolve().parents[2]
work = root/'.work/v242'
assets = root/'src/assets'
Image.open(work/'cabinet.png').convert('RGB').crop((0,0,1920,864)).save(assets/'cabinet.jpg',quality=94,subsampling=0)
# Recover premultiplied edges from the beauty pass, using the object pass as a mask.
rect=(0,540,1920,738)
mask=np.asarray(Image.open(work/'rails.png').crop(rect))[:,:,3:4].astype(np.float32)/255
beauty=np.asarray(Image.open(work/'complete.png').convert('RGB').crop(rect),dtype=np.float32)
base=np.asarray(Image.open(work/'cabinet.png').convert('RGB').crop(rect),dtype=np.float32)
fg=(beauty-(1-mask)*base)/np.maximum(mask,.01)
Image.fromarray(np.clip(np.concatenate([fg*mask,mask*255],axis=2),0,255).astype('uint8')).save(assets/'guard.png',optimize=True)
