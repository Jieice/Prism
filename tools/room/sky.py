"""Composite Poly Haven CC0 panoramas with the transparent Blender interiors."""
from pathlib import Path
import cv2
import numpy as np
import subprocess

root = Path(__file__).resolve().parents[2]
work = root/'.work/v244'
work.mkdir(exist_ok=True, parents=True)
cv2.setNumThreads(2)
# Equirectangular coordinates of the horizon, and width of the crop in turns.
views = [('shanghai_bund', .428, 457, .253),
         ('alps_field', .625, 338, .245),
         ('qwantani_sunset', .58333, 323, .247)]
for mode, (name, center, horizon, span) in enumerate(views):
    path = work/(name+'.jpg')
    if (root/'.work/v240'/path.name).exists():
        path = root/'.work/v240'/path.name
    if not path.exists():
        url = 'https://dl.polyhaven.org/file/ph-assets/HDRIs/extra/Tonemapped%20JPG/'+name+'.jpg'
        subprocess.run(['curl.exe','-fLsS',url,'-o',str(path)],check=True)
    pano = cv2.imread(str(path))
    h,w = pano.shape[:2]
    y,x = np.mgrid[:1080,:1920].astype('float32')
    f = 1920/(2*np.pi*span)
    u = center+(x-920)*span/1920
    v = .5+np.arctan((y-horizon)/f)/np.pi
    photo = cv2.remap(pano, u*w, v*h, cv2.INTER_LANCZOS4, borderMode=cv2.BORDER_WRAP)
    # A lower horizon leaves room for the lyrics above the skyline.
    horizon2 = (596,615,578)[mode]
    v2 = .5+np.arctan((y-horizon2)/f)/np.pi
    wide = cv2.remap(pano,u*w,v2*h,cv2.INTER_LANCZOS4,borderMode=cv2.BORDER_WRAP)
    cv2.imwrite(str(root/f'src/assets/view{mode}.jpg'),wide,[cv2.IMWRITE_JPEG_QUALITY,93])
    del pano
    rgb = photo.astype('float32')/255
    if mode == 0:
        rgb = rgb**1.44 * [.96,.88,.90]
    if mode == 1:
        rgb = rgb**1.15 * [.99,1.01,1.02]
    if mode == 2:
        rgb = rgb**1.22 * [.82,.93,1.01]
    # Glass, atmospheric perspective and reflected light from the reading lamp.
    palette = ([.26,.175,.112],[.79,.735,.62],[.43,.49,.79])[mode]
    haze = .085+.14*np.exp(-((y-horizon)/138)**2)
    rgb = rgb*(1-haze[:,:,None])+haze[:,:,None]*palette
    rgb = cv2.GaussianBlur(rgb,(0,0),[.72,.87,.78][mode])
    rgb *= (1-.2*np.exp(-((x-365)/94)**2)-.17*(1-y/1080))[:,:,None]
    reflection = np.exp(-((x-558)/82)**2-((y-292)/32)**2)
    rgb += reflection[:,:,None]*[.09,.19,.32]*[1,.10,.58][mode]
    # A small amount of halation at bright lights, baked once, outside the window only.
    bright = np.clip(rgb-.67,0,1)
    rgb += cv2.GaussianBlur(bright,(0,0),6)*.36
    rgb += cv2.GaussianBlur(bright,(0,0),24)*.45
    scene = cv2.imread(str(work/f'interior{mode}.png'),cv2.IMREAD_UNCHANGED)/255.
    alpha = scene[:,:,3:4]
    combined = rgb*(1-alpha)+scene[:,:,:3]*alpha
    # The mullion casts a soft oblique shadow across the listening desk.
    sun = [0,.23,.34][mode]
    shadow = np.exp(-((x-365-(y-468)*.83)/43)**2)*np.clip((y-467)/25,0,1)
    combined *= (1-shadow*sun)[:,:,None]
    # Sharpen the in-focus furniture only, preserving soft glass reflections.
    combined += .36*alpha*(combined-cv2.GaussianBlur(combined,(0,0),1.12))
    cv2.imwrite(str(root/f'src/assets/room{mode}.jpg'),np.uint8(np.clip(combined*255,0,255)),[cv2.IMWRITE_JPEG_QUALITY,95])
