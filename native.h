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
int startSong(Source* s);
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
uint16_t* takeDrop(void);
void setupFrame(void *win);
void setCinema(void* win,int on);
void windowCmd(void *win,int cmd);
unsigned char *raster(const uint16_t* text, int size, int weight, int family, int* width, int* height);
