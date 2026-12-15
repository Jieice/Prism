"""Composite Poly Haven CC0 panoramas with the transparent Blender interiors."""
from pathlib import Path
import cv2
import numpy as np
import subprocess

root = Path(__file__).resolve().parents[2]
work = root/'.work/v240'
work.mkdir(exist_ok=True, parents=True)
cv2.setNumThreads(2)
# Equirectangular coordinates of the horizon, and width of the crop in turns.
views = [('shanghai_bund', .428, 562, .25),
         ('alps_field', .625, 415, .257),
         ('qwantani_sunset', .58333, 326, .227)]
for mode, (name, center, horizon, span) in enumerate(views):
    path = work/(name+'.jpg')
    if not path.exists():
        url = 'https://dl.polyhaven.org/file/ph-assets/HDRIs/extra/Tonemapped%20JPG/'+name+'.jpg'
        subprocess.run(['curl.exe','-fLsS',url,'-o',str(path)],check=True)
    pano = cv2.imread(str(path))
    h,w = pano.shape[:2]
    y,x = np.mgrid[:1080,:1920].astype('float32')
    f = 1920/(2*np.pi*span)
    u = center+(x-645)*span/1920
    v = .5+np.arctan((y-horizon)/f)/np.pi
    photo = cv2.remap(pano, u*w, v*h, cv2.INTER_LANCZOS4, borderMode=cv2.BORDER_WRAP)
    del pano
    rgb = photo.astype('float32')/255
    if mode == 0:
        rgb = rgb**1.44 * [.96,.88,.90]
    if mode == 1:
        rgb = rgb**1.15 * [.99,1.01,1.02]
    if mode == 2:
        rgb = rgb**1.22 * [.82,.93,1.01]
    # A small amount of halation at bright lights, baked once, outside the window only.
    bright = np.clip(rgb-.67,0,1)
    rgb += cv2.GaussianBlur(bright,(0,0),6)*.36
    rgb += cv2.GaussianBlur(bright,(0,0),24)*.45
    scene = cv2.imread(str(work/f'interior{mode}.png'),cv2.IMREAD_UNCHANGED)/255.
    alpha = scene[:,:,3:4]
    combined = rgb*(1-alpha)+scene[:,:,:3]*alpha
    blurred = cv2.GaussianBlur(combined,(0,0),19)
    fade = np.clip((x-963)/124,0,1)[:,:,None]
    combined += (blurred-combined)*fade
    cv2.imwrite(str(root/f'src/assets/room{mode}.jpg'),np.uint8(np.clip(combined*255,0,255)),[cv2.IMWRITE_JPEG_QUALITY,93])
