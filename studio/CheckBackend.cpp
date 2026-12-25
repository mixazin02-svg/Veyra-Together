// SPDX-License-Identifier: GPL-3.0-only
// Test-only child for the portable launcher. Never shipped.
#include <cstdlib>
#include <string>
int main(int argc, char **argv){
    if (argc != 3 || std::string(argv[2]) != "argument with spaces") return 3;
    if (std::getenv("QML_DISK_CACHE_PATH")) return 5; // 17.1: the folder of the old screens
    const char* mode = std::getenv("VEYRA_UI_RHI");
    const char* qt = std::getenv("QT_QUICK_BACKEND");
    const std::string actual = qt ? qt : (mode ? mode : "");
    return actual == argv[1] ? 0 : 4;
}
