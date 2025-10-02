cmake_minimum_required(VERSION 4.1)


project(WasmTorrent
    VERSION 0.1.0
    DESCRIPTION "A BitTorrent client for the web using WebAssembly"
    LANGUAGES C CXX
)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)


include (cmake/Files.cmake)

add_executable(wasm_torrent ${WASM_TORRENT_SOURCES} ${WASM_TORRENT_HEADERS})
target_include_directories(wasm_torrent PRIVATE ${CMAKE_CURRENT_SOURCE_DIR}/include)
