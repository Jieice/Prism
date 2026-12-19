#pragma once
#include <stdint.h>
#include <stdlib.h>
typedef struct Source Source;
Source* openSong(const uint16_t* path, int type);
void closeSong(Source* s);
unsigned hz(Source* s);
unsigned bits(Source* s);
double duration(Source* s);
int sampleBlock(Source* s, float *samples, int frames);
typedef struct {uint16_t id[64]; char name[256];} Endpoint;
Endpoint *listOutputs(unsigned *count);
int startSong(Source* s,const uint16_t *id,int exclusive);
int streamRate(void);
void adjustGain(float gain,int immediate);
void setMeter(int enabled);
void meterLevels(float *levels);
void pauseSong(Source* s);
int seekSong(Source* s, double seconds);
double position(Source* s);
void tune(const double* coeff, int count, double gain, int rate, int immediate);
void applyEQ(float* data,int frames);
void setLevel(float v);
void audioExit(void);
int musicPath(uint16_t *buf);
int pickSongs(void* win,uint16_t* files,int limit);
void idleWait(int ms);
int covered(void *win);
extern void *endEvent;
uint16_t* takeDrop(void);
void setupFrame(void *win);
void setCinema(void* win,int on);
void windowCmd(void *win,int cmd);
unsigned char *raster(const uint16_t* text, int size, int weight, int family, int* width, int* height);
int saveList(void *win,uint16_t *file,int n);

#define PR_MESSAGE (0x8000+61)
enum {PR_TOGGLE=1,PR_NEXT,PR_PREV,PR_PLAY,PR_PAUSE,PR_RESTORE,PR_EXIT,PR_DESKTOP,PR_MINI};
int connectMedia(void *win);
void updateMedia(const uint16_t *title,const uint16_t *artist,int playing);
void disconnectMedia(void);

int takeAction(void);
int toTray(void *win,int hide);
int desktopText(const uint16_t *one,const uint16_t *two,int show);
void miniFrame(void *win,int on);

void setBalance(float value);
void fadeSong(void);
int enqueue(Source *s,Source *next,float gain);
int dequeue(int cancel);
int outputLost(void);
int getMixRate(const uint16_t *id);
int deviceChanged(void);
void watchOutputs(int start);
void *beginListen(int hz,int capacity,const uint16_t *id);
int listenFrames(void *ptr);
int endListen(void *ptr,void *dst);
#define CUE_HZ 24000
#define CUE_SAMPLES 4080
int playCue(const float *data,const uint16_t *id,int channel);
void reverseStereo(int reverse);
void stopCue(void);
void *movieOpen(const uint16_t *path,int *w,int *h);
int movieRead(void *handle,void *dst,int64_t *time100ns);
int movieRestart(void *handle);
void movieClose(void *handle);
void speakerMix(float ll,float lr,float rl,float rr);
