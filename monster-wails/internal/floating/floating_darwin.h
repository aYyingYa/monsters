#ifndef MONSTER_FLOATING_DARWIN_H
#define MONSTER_FLOATING_DARWIN_H

#include <stdbool.h>

int setFloatingClickThrough(bool enabled);
void configureFloatingWindow(void);
int isFloatingWindowStyleMask(unsigned long styleMask);

#endif
