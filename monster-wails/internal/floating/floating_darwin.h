#ifndef MONSTER_FLOATING_DARWIN_H
#define MONSTER_FLOATING_DARWIN_H

#include <stdbool.h>

int setFloatingClickThrough(bool enabled);
void configureFloatingWindow(void);
int isFloatingWindowStyleMask(unsigned long styleMask);
int getFloatingWindowPosition(int *x, int *y);
int setFloatingWindowPosition(int x, int y);
int centerFloatingWindow(void);

#endif
