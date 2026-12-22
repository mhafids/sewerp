/**
 * Utility for triggering haptic vibration feedback on mobile devices.
 * Uses navigator.vibrate if supported, fails silently otherwise.
 */

export const haptics = {
  /**
   * Light vibration for standard button taps or chip selections (20ms).
   */
  light() {
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
      try {
        navigator.vibrate(20);
      } catch {}
    }
  },

  /**
   * Success vibration pattern for batch completion, QC pass, or barcode scan success (40ms, 20ms pause, 40ms).
   */
  success() {
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
      try {
        navigator.vibrate([40, 20, 40]);
      } catch {}
    }
  },

  /**
   * Warning vibration pattern for blocker alert or validation failure (60ms, 40ms pause, 60ms).
   */
  warning() {
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
      try {
        navigator.vibrate([60, 40, 60]);
      } catch {}
    }
  },
};
