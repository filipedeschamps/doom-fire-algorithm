#include "raylib.h"

// ---------- Settings ----------
const int FIRE_WIDTH  = 200;   // fire pixels across
const int FIRE_HEIGHT = 110;   // fire pixels down
const int PIXEL_SIZE  = 7;     // size of each fire pixel on screen
const int MAX_HEAT    = 36;    // hottest value
const int MAX_LEVEL   = 12;    // number of up/down steps

// ---------- Colors ----------
// Each palette has 37 colors: color 0 is coldest, color 36 is hottest.
// This is just a long list of colors, so you can scroll past it.

const int PALETTE_COUNT = 6;
const int COLOR_COUNT = 37;

const char* paletteNames[PALETTE_COUNT] = {
    "Classic Fire", "Ice Blue", "Sorcerer's Emerald", "Void Vortex", "Crimson Curse", "Phantom Soul"
};

Color palettes[PALETTE_COUNT][COLOR_COUNT] = {
    // Classic Fire
    {
        {0, 0, 0, 255}, {7, 7, 7, 255}, {31, 7, 7, 255}, {47, 15, 7, 255}, {71, 15, 7, 255}, {87, 23, 7, 255},
        {103, 31, 7, 255}, {119, 31, 7, 255}, {143, 39, 7, 255}, {159, 47, 7, 255}, {175, 63, 7, 255}, {191, 71, 7, 255},
        {199, 71, 7, 255}, {223, 79, 7, 255}, {223, 87, 7, 255}, {223, 87, 7, 255}, {215, 95, 7, 255}, {215, 95, 7, 255},
        {215, 103, 15, 255}, {207, 111, 15, 255}, {207, 119, 15, 255}, {207, 127, 15, 255}, {207, 135, 23, 255}, {199, 135, 23, 255},
        {199, 143, 23, 255}, {199, 151, 31, 255}, {191, 159, 31, 255}, {191, 159, 31, 255}, {191, 167, 39, 255}, {191, 167, 39, 255},
        {191, 175, 47, 255}, {183, 175, 47, 255}, {183, 183, 47, 255}, {183, 183, 55, 255}, {207, 207, 111, 255}, {223, 223, 159, 255},
        {239, 239, 199, 255},
    },
    // Ice Blue
    {
        {0, 0, 0, 255}, {0, 7, 7, 255}, {7, 31, 47, 255}, {7, 47, 71, 255}, {7, 63, 95, 255}, {15, 79, 119, 255},
        {15, 95, 143, 255}, {23, 111, 167, 255}, {31, 127, 191, 255}, {39, 143, 207, 255}, {47, 159, 223, 255}, {63, 175, 239, 255},
        {79, 191, 247, 255}, {95, 207, 255, 255}, {111, 215, 255, 255}, {127, 223, 255, 255}, {143, 231, 255, 255}, {159, 235, 255, 255},
        {175, 239, 255, 255}, {191, 243, 255, 255}, {207, 247, 255, 255}, {215, 247, 255, 255}, {223, 239, 255, 255}, {223, 231, 255, 255},
        {223, 223, 255, 255}, {215, 215, 255, 255}, {207, 207, 255, 255}, {199, 199, 255, 255}, {191, 191, 255, 255}, {183, 183, 255, 255},
        {175, 175, 255, 255}, {167, 167, 255, 255}, {159, 159, 255, 255}, {191, 191, 255, 255}, {215, 215, 255, 255}, {239, 239, 255, 255},
        {255, 255, 255, 255},
    },
    // Sorcerer's Emerald
    {
        {0, 0, 0, 255}, {0, 6, 2, 255}, {0, 13, 4, 255}, {0, 20, 6, 255}, {0, 26, 8, 255}, {0, 33, 10, 255},
        {0, 40, 12, 255}, {0, 49, 14, 255}, {0, 58, 16, 255}, {0, 67, 18, 255}, {0, 76, 20, 255}, {0, 85, 22, 255},
        {0, 95, 25, 255}, {1, 106, 26, 255}, {3, 118, 28, 255}, {5, 130, 30, 255}, {6, 141, 31, 255}, {8, 153, 33, 255},
        {10, 165, 35, 255}, {20, 175, 35, 255}, {30, 185, 36, 255}, {40, 195, 37, 255}, {50, 205, 38, 255}, {60, 215, 39, 255},
        {70, 225, 40, 255}, {88, 230, 46, 255}, {106, 235, 53, 255}, {125, 240, 60, 255}, {143, 245, 66, 255}, {161, 250, 73, 255},
        {180, 255, 80, 255}, {190, 255, 101, 255}, {200, 255, 123, 255}, {210, 255, 145, 255}, {220, 255, 166, 255}, {230, 255, 188, 255},
        {240, 255, 210, 255},
    },
    // Void Vortex
    {
        {0, 0, 0, 255}, {4, 0, 8, 255}, {8, 0, 16, 255}, {12, 0, 25, 255}, {16, 0, 33, 255}, {20, 0, 41, 255},
        {25, 0, 50, 255}, {32, 0, 63, 255}, {40, 0, 76, 255}, {47, 0, 90, 255}, {55, 0, 103, 255}, {62, 0, 116, 255},
        {70, 0, 130, 255}, {80, 3, 141, 255}, {90, 6, 153, 255}, {100, 10, 165, 255}, {110, 13, 176, 255}, {120, 16, 188, 255},
        {130, 20, 200, 255}, {140, 26, 209, 255}, {150, 33, 218, 255}, {160, 40, 227, 255}, {170, 46, 236, 255}, {180, 53, 245, 255},
        {190, 60, 255, 255}, {196, 75, 255, 255}, {203, 90, 255, 255}, {210, 105, 255, 255}, {216, 120, 255, 255}, {223, 135, 255, 255},
        {230, 150, 255, 255}, {234, 164, 255, 255}, {238, 178, 255, 255}, {242, 192, 255, 255}, {246, 206, 255, 255}, {250, 220, 255, 255},
        {255, 235, 255, 255},
    },
    // Crimson Curse
    {
        {0, 0, 0, 255}, {7, 0, 0, 255}, {15, 0, 0, 255}, {22, 0, 0, 255}, {30, 0, 0, 255}, {37, 0, 0, 255},
        {45, 0, 0, 255}, {54, 0, 0, 255}, {63, 0, 1, 255}, {72, 0, 2, 255}, {81, 0, 3, 255}, {90, 0, 4, 255},
        {100, 0, 5, 255}, {111, 0, 6, 255}, {123, 0, 8, 255}, {135, 0, 10, 255}, {146, 0, 11, 255}, {158, 0, 13, 255},
        {170, 0, 15, 255}, {180, 3, 17, 255}, {190, 6, 20, 255}, {200, 10, 22, 255}, {210, 13, 25, 255}, {220, 16, 27, 255},
        {230, 20, 30, 255}, {234, 33, 38, 255}, {238, 46, 46, 255}, {242, 60, 55, 255}, {246, 73, 63, 255}, {250, 86, 71, 255},
        {255, 100, 80, 255}, {255, 119, 100, 255}, {255, 138, 120, 255}, {255, 157, 140, 255}, {255, 176, 160, 255}, {255, 195, 180, 255},
        {255, 215, 200, 255},
    },
    // Phantom Soul
    {
        {0, 0, 0, 255}, {3, 5, 5, 255}, {6, 10, 11, 255}, {10, 15, 17, 255}, {13, 20, 23, 255}, {16, 25, 29, 255},
        {20, 30, 35, 255}, {25, 37, 43, 255}, {31, 45, 51, 255}, {37, 52, 60, 255}, {43, 60, 68, 255}, {49, 67, 76, 255},
        {55, 75, 85, 255}, {62, 84, 94, 255}, {70, 93, 103, 255}, {77, 102, 112, 255}, {85, 111, 121, 255}, {92, 120, 130, 255},
        {100, 130, 140, 255}, {110, 140, 150, 255}, {120, 151, 160, 255}, {130, 162, 170, 255}, {140, 173, 180, 255}, {150, 184, 190, 255},
        {160, 195, 200, 255}, {169, 202, 206, 255}, {178, 210, 213, 255}, {187, 217, 220, 255}, {196, 225, 226, 255}, {205, 232, 233, 255},
        {215, 240, 240, 255}, {221, 242, 242, 255}, {228, 245, 245, 255}, {235, 247, 247, 255}, {241, 250, 250, 255}, {248, 252, 252, 255},
        {255, 255, 255, 255},
    },
};

// ---------- Data ----------
// One heat number for every pixel, stored row after row.
// The pixel at (column, row) is at: column + FIRE_WIDTH * row
int fire[FIRE_WIDTH * FIRE_HEIGHT];

int fireLevel = MAX_LEVEL;     // 0 = off, 12 = strongest
int currentPalette = 0;        // which color set we are using

// ---------- Fire ----------

// Fill the bottom row with maximum heat. This is the fuel.
void lightBottomRow() {
    for (int column = 0; column < FIRE_WIDTH; column++) {
        fire[column + FIRE_WIDTH * (FIRE_HEIGHT - 1)] = MAX_HEAT;
    }
}

// Heat rises: every pixel copies the pixel below it,
// loses 0 or 1 heat, and may drift one step left.
void updateFire() {
    for (int column = 0; column < FIRE_WIDTH; column++) {
        for (int row = 0; row < FIRE_HEIGHT - 1; row++) {
            int index = column + FIRE_WIDTH * row;
            int loss = GetRandomValue(0, 1);
            int heat = fire[index + FIRE_WIDTH] - loss;

            if (heat < 0) {
                heat = 0;
            }
            if (index - loss >= 0) {
                fire[index - loss] = heat;
            }
        }
    }
}

void increaseFire() {
    if (fireLevel == MAX_LEVEL) {
        return;   // already at the top
    }
    fireLevel++;

    for (int column = 0; column < FIRE_WIDTH; column++) {
        int index = column + FIRE_WIDTH * (FIRE_HEIGHT - 1);
        fire[index] = fire[index] + GetRandomValue(0, 6);

        if (fire[index] > MAX_HEAT || fireLevel == MAX_LEVEL) {
            fire[index] = MAX_HEAT;
        }
    }
}

void decreaseFire() {
    if (fireLevel == 0) {
        return;   // already off
    }
    fireLevel--;

    for (int column = 0; column < FIRE_WIDTH; column++) {
        int index = column + FIRE_WIDTH * (FIRE_HEIGHT - 1);
        fire[index] = fire[index] - GetRandomValue(0, 6);

        if (fire[index] < 0 || fireLevel == 0) {
            fire[index] = 0;
        }
    }
}

// ---------- Input ----------

// Was this button just pressed on any controller?
bool padPressed(int button) {
    for (int pad = 0; pad < 4; pad++) {
        if (IsGamepadAvailable(pad) && IsGamepadButtonPressed(pad, button)) {
            return true;
        }
    }
    return false;
}

// Was this key just pressed, or is it being held down?
bool keyPressed(int key) {
    return IsKeyPressed(key) || IsKeyPressedRepeat(key);
}

// LEFT_FACE means the D-pad. RIGHT_FACE means the four round buttons.
void handleInput() {
    if (keyPressed(KEY_UP) || padPressed(GAMEPAD_BUTTON_LEFT_FACE_UP) || padPressed(GAMEPAD_BUTTON_RIGHT_FACE_UP)) {
        increaseFire();
    }
    if (keyPressed(KEY_DOWN) || padPressed(GAMEPAD_BUTTON_LEFT_FACE_DOWN) || padPressed(GAMEPAD_BUTTON_RIGHT_FACE_DOWN)) {
        decreaseFire();
    }
    if (IsKeyPressed(KEY_RIGHT) || padPressed(GAMEPAD_BUTTON_LEFT_FACE_RIGHT) || padPressed(GAMEPAD_BUTTON_RIGHT_FACE_RIGHT)) {
        currentPalette = (currentPalette + 1) % PALETTE_COUNT;
    }
    if (IsKeyPressed(KEY_LEFT) || padPressed(GAMEPAD_BUTTON_LEFT_FACE_LEFT) || padPressed(GAMEPAD_BUTTON_RIGHT_FACE_LEFT)) {
        currentPalette = (currentPalette + PALETTE_COUNT - 1) % PALETTE_COUNT;
    }
}

// ---------- Drawing ----------

// Draw every pixel as a small square. Its heat picks its color.
void drawFire() {
    for (int row = 0; row < FIRE_HEIGHT; row++) {
        for (int column = 0; column < FIRE_WIDTH; column++) {
            int heat = fire[column + FIRE_WIDTH * row];
            Color color = palettes[currentPalette][heat];
            DrawRectangle(column * PIXEL_SIZE, row * PIXEL_SIZE, PIXEL_SIZE, PIXEL_SIZE, color);
        }
    }
}

void drawInfo() {
    DrawText(TextFormat("UP/DOWN: Intensity | LEFT/RIGHT: Palette [%s]", paletteNames[currentPalette]),
             20, 20, 20, RAYWHITE);

    // Show which controller the program can see
    const char* controller = "none detected";
    for (int pad = 0; pad < 4; pad++) {
        if (IsGamepadAvailable(pad)) {
            controller = GetGamepadName(pad);
        }
    }
    DrawText(TextFormat("Controller: %s", controller), 20, 50, 20, GRAY);
}

// ---------- Main program ----------
int main() {
    InitWindow(FIRE_WIDTH * PIXEL_SIZE, FIRE_HEIGHT * PIXEL_SIZE, "Doom Fire Effect");
    SetTargetFPS(60);
    lightBottomRow();

    // Repeats 60 times a second until the window is closed
    while (!WindowShouldClose()) {
        handleInput();
        updateFire();

        BeginDrawing();
        ClearBackground(BLACK);
        drawFire();
        drawInfo();
        EndDrawing();
    }

    CloseWindow();
    return 0;
}