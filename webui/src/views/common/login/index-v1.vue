<script setup lang="ts">
import { ArrowRight, Menu, X } from "lucide-vue-next";
import { ref } from "vue";

const VIDEO_URL =
  "https://d8j0ntlcm91z4.cloudfront.net/user_38xzZboKViGWJOttwIXH07lWA1P/hf_20260622_204221_5339e40b-e73d-4ab0-9c65-79c18c66fd50.mp4";

const mobileMenuOpen = ref(false);

const navLinks = ["Home", "Projects", "Studio", "Reach Us"];

function closeMobileMenu() {
  mobileMenuOpen.value = false;
}
</script>

<template>
  <main
    id="top"
    class="relative h-screen w-full overflow-hidden bg-black font-geist"
  >
    <video
      :src="VIDEO_URL"
      class="absolute inset-0 h-full w-full object-cover"
      style="object-position: 70% center"
      autoplay
      muted
      loop
      playsinline
      aria-hidden="true"
    ></video>

    <header
      class="absolute inset-x-0 top-0 z-30 flex items-center justify-between px-6 py-5 md:px-12 lg:px-16"
    >
      <a
        href="#top"
        class="text-lg font-semibold tracking-tight text-white sm:text-xl"
        aria-label="Foldcraft home"
        @click="closeMobileMenu"
      >
        Foldcraft
      </a>

      <nav
        class="hidden items-center gap-8 md:flex"
        aria-label="Desktop navigation"
      >
        <a
          v-for="link in navLinks"
          :key="link"
          :href="`#${link.toLowerCase().replace(' ', '-')}`"
          class="text-sm text-white/80 transition-colors hover:text-white"
        >
          {{ link }}
        </a>
      </nav>

      <a
        href="#reach-us"
        class="hidden rounded-lg bg-white px-5 py-2 text-sm font-medium text-black transition-transform hover:scale-105 md:inline-flex"
      >
        Let's Talk
      </a>

      <button
        type="button"
        class="relative z-50 flex h-10 w-10 items-center justify-center rounded-lg text-white transition-transform active:scale-90 md:hidden"
        :aria-expanded="mobileMenuOpen"
        aria-controls="mobile-menu"
        aria-label="Toggle navigation menu"
        @click="mobileMenuOpen = !mobileMenuOpen"
      >
        <Menu
          :size="22"
          :stroke-width="1.8"
          class="absolute transition-all duration-300"
          :class="
            mobileMenuOpen
              ? 'rotate-90 scale-0 opacity-0'
              : 'rotate-0 scale-100 opacity-100'
          "
        />
        <X
          :size="22"
          :stroke-width="1.8"
          class="absolute transition-all duration-300"
          :class="
            mobileMenuOpen
              ? 'rotate-0 scale-100 opacity-100'
              : '-rotate-90 scale-0 opacity-0'
          "
        />
      </button>
    </header>

    <div
      id="mobile-menu"
      class="absolute inset-x-0 top-0 z-20 h-0 overflow-hidden bg-black/98 opacity-0 backdrop-blur-xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)]"
      :class="
        mobileMenuOpen
          ? 'pointer-events-auto h-screen opacity-100'
          : 'pointer-events-none'
      "
      aria-label="Mobile navigation"
    >
      <nav
        class="flex h-full flex-col justify-center px-8 transition-all delay-100 duration-500"
        :class="
          mobileMenuOpen
            ? 'translate-y-0 opacity-100'
            : 'translate-y-8 opacity-0'
        "
      >
        <a
          v-for="link in navLinks"
          :key="link"
          :href="`#${link.toLowerCase().replace(' ', '-')}`"
          class="py-2 text-3xl font-medium text-white/90 transition-colors hover:text-white"
          @click="closeMobileMenu"
        >
          {{ link }}
        </a>
        <a
          href="#reach-us"
          class="mt-6 inline-flex w-fit rounded-full bg-white px-8 py-3.5 text-base font-medium text-black transition-transform hover:scale-105"
          @click="closeMobileMenu"
        >
          Let's Talk
        </a>
      </nav>
    </div>

    <section
      class="relative z-10 flex h-[calc(100vh-80px)] flex-col justify-between px-6 pb-10 pt-12 sm:pb-12 sm:pt-16 md:px-12 md:pb-16 md:pt-20 lg:px-16"
      aria-labelledby="hero-heading"
    >
      <div class="max-w-3xl">
        <p
          class="mb-4 text-xs text-white/90 animate-[fadeSlideUp_0.8s_ease_0.2s_both] sm:mb-6 sm:text-sm"
        >
          Brand &amp; Visual Storytelling
        </p>
        <h1
          id="hero-heading"
          class="text-3xl font-medium leading-[1.1] tracking-tight text-white animate-[fadeSlideUp_0.8s_ease_0.4s_both] sm:text-5xl md:text-6xl lg:text-7xl"
        >
          Shaping visual<br />
          narratives,<br />
          one pixel at a time.
        </h1>
      </div>

      <div>
        <p
          class="mb-5 max-w-sm text-sm leading-relaxed text-white/60 animate-[fadeSlideUp_0.8s_ease_0.7s_both] sm:mb-6 sm:max-w-lg sm:text-base md:text-lg"
        >
          Turning vision into reality through craft, motion, and an endless
          pursuit of beauty.
        </p>
        <a
          href="#projects"
          class="inline-flex items-center gap-2 rounded-lg bg-white px-5 py-2.5 text-sm font-medium text-black transition-transform hover:scale-105 sm:px-6 sm:py-3 animate-[fadeSlideUp_0.8s_ease_0.9s_both]"
        >
          Explore Work
          <ArrowRight :size="16" :stroke-width="2" aria-hidden="true" />
        </a>
      </div>
    </section>
  </main>
</template>
