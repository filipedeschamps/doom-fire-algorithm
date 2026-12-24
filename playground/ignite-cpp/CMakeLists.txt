cmake_minimum_required(VERSION 3.20)
project(Doom_Fire_Algorithm CXX)

set(CMAKE_CXX_STANDARD 17)

# Automatically locate Homebrew packages on Apple Silicon/Intel Macs
if(APPLE)
    list(APPEND CMAKE_PREFIX_PATH "/opt/homebrew")
endif()

# Find Raylib library package
find_package(raylib REQUIRED)

# Build executable matching CLion's target name
add_executable(Doom_Fire_Algorithm main.cpp)

# Link Raylib to the correct target
target_link_libraries(Doom_Fire_Algorithm PRIVATE raylib)