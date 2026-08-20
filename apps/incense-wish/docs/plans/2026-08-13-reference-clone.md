# Incense Wish Reference Clone Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Recreate the public reference app's black, minimal incense ritual experience inside the existing UniApp project while preserving the current wish APIs.

**Architecture:** Keep the existing UniApp routes and API client. Add a small pure ritual-state module, rebuild the home screen around a generated altar asset and CSS smoke, and restyle secondary routes with the same black/white visual language.

**Tech Stack:** Vue 3, UniApp, Node test runner, GPT Image 2 raster assets.

### Task 1: Ritual state model

**Files:** Create `client-uniapp/utils/ritual.js`; test `client-uniapp/utils/ritual.test.js`.

1. Write tests for three reference ritual states and index wrapping.
2. Run the test and confirm the missing module failure.
3. Implement the minimum normalization helpers.
4. Run tests and confirm they pass.

### Task 2: Reference-faithful home screen

**Files:** Modify `client-uniapp/pages/index/index.vue`, `client-uniapp/pages.json`, and generated assets.

1. Replace the card UI with a full-screen black ritual stage.
2. Add title, settings, altar, smoke, state picker, wish and ignition controls.
3. Preserve API lighting and polling behavior.
4. Build H5 and inspect at 390 × 844.

### Task 3: Secondary screens and verification

**Files:** Modify wish/create, wish/list, mine, and global theme.

1. Apply the same minimal black visual language.
2. Build H5 and run unit tests.
3. Compare the rendered home state with the captured reference screenshot.
