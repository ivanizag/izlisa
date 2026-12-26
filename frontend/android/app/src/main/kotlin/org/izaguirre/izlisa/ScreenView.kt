package org.izaguirre.izlisa

import android.content.Context
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.RectF
import android.view.Choreographer
import android.view.InputDevice
import android.view.MotionEvent
import android.view.PointerIcon
import android.view.View
import org.izaguirre.izlisa.bridge.Machine
import java.nio.ByteBuffer
import kotlin.math.abs
import kotlin.math.hypot
import kotlin.math.min
import kotlin.math.roundToInt

/**
 * The screen of the machine, and the finger on it as its mouse.
 *
 * A touch puts the pointer under the finger and holds the button down, so a
 * menu is pulled down and an icon dragged as they are with a mouse. As a
 * trackpad, the finger moves the pointer from wherever it is instead, a tap
 * clicks, and a tap followed by a drag drags: slower, and exact.
 *
 * Two fingers are for the view and not for the machine: they make the screen
 * larger and move it.
 */
class ScreenView(context: Context) : View(context), Choreographer.FrameCallback {
    var isTrackpad = false

    /** Called once a frame while there is a machine. */
    var onFrame: (() -> Unit)? = null

    var machine: Machine? = null
        set(value) {
            letGo()
            field = value
            if (value != null) {
                columns = value.width().toInt()
                rows = value.height().toInt()
                pixelHeight = value.pixelHeight().toFloat()
                shown = ByteArray(columns * rows * 4)
                next = ByteArray(columns * rows * 4)
                bitmap = Bitmap.createBitmap(columns, rows, Bitmap.Config.ARGB_8888)
                pointerX = columns / 2f
                pointerY = rows / 2f
            } else {
                bitmap = null
            }
            place()
            invalidate()
        }

    /** The screen as it is on the view, for a screenshot. */
    var bitmap: Bitmap? = null
        private set

    private var columns = 720
    private var rows = 364

    /** For a pixel of width 1: the ones of the Lisa are taller than wide. */
    private var pixelHeight = 1.5f
    private var shown = ByteArray(0)
    private var next = ByteArray(0)
    private val area = RectF()
    private val paint = Paint(Paint.FILTER_BITMAP_FLAG)
    private val lamp = Paint(Paint.ANTI_ALIAS_FLAG)

    /** The lights that are on, the floppy's and the hard disks'. */
    private var lit = false to false

    init {
        setBackgroundColor(Color.BLACK)
        // The machine draws a pointer of its own under the one of a mouse
        pointerIcon = PointerIcon.getSystemIcon(context, PointerIcon.TYPE_NULL)
    }

    // The picture

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        Choreographer.getInstance().postFrameCallback(this)
    }

    override fun onDetachedFromWindow() {
        Choreographer.getInstance().removeFrameCallback(this)
        super.onDetachedFromWindow()
    }

    override fun doFrame(frameTimeNanos: Long) {
        Choreographer.getInstance().postFrameCallback(this)
        val running = machine ?: return

        running.readScreen(next)
        if (!next.contentEquals(shown)) {
            shown = next.also { next = shown }
            bitmap?.copyPixelsFromBuffer(ByteBuffer.wrap(shown))
            invalidate()
        }
        val lights = running.floppyLight() to running.hardDiskLight()
        if (lights != lit) {
            lit = lights
            invalidate()
        }
        onFrame?.invoke()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) = place()

    /** How many times larger than what fits, and the point in the middle, of 1. */
    private var zoom = 1f
    private var middleX = 0.5f
    private var middleY = 0.5f

    private fun place() {
        if (width == 0 || height == 0) return
        val scale = min(width.toFloat() / columns, height / (rows * pixelHeight)) * zoom
        val wide = columns * scale
        val tall = rows * pixelHeight * scale
        middleX = inside(middleX, width / wide)
        middleY = inside(middleY, height / tall)
        val left = width / 2 - middleX * wide
        val top = height / 2 - middleY * tall
        area.set(left, top, left + wide, top + tall)
        invalidate()
    }

    /** The middle that leaves nothing empty at a side, for the part that is seen. */
    private fun inside(middle: Float, seen: Float) =
        if (seen >= 1) 0.5f else middle.coerceIn(seen / 2, 1 - seen / 2)

    /** Moves the view for the pointer to be in it, when a finger pushes it. */
    private fun follow() {
        if (zoom == 1f) return
        val x = area.left + (pointerX + 0.5f) * area.width() / columns
        val y = area.top + (pointerY + 0.5f) * area.height() / rows
        val margin = FOLLOW_MARGIN_DP * resources.displayMetrics.density
        val dx = x - x.coerceIn(margin, maxOf(margin, width - margin))
        val dy = y - y.coerceIn(margin, maxOf(margin, height - margin))
        if (dx == 0f && dy == 0f) return
        middleX += dx / area.width()
        middleY += dy / area.height()
        place()
    }

    // Two fingers

    private var isPinching = false
    private var apart = 0f
    private var betweenX = 0f
    private var betweenY = 0f

    private fun measure(event: MotionEvent) {
        apart = hypot(event.getX(0) - event.getX(1), event.getY(0) - event.getY(1))
        betweenX = (event.getX(0) + event.getX(1)) / 2
        betweenY = (event.getY(0) + event.getY(1)) / 2
    }

    /** What is between the fingers stays between them. */
    private fun pinch(event: MotionEvent) {
        if (apart == 0f) return measure(event)
        val before = apart
        val x = (betweenX - area.left) / area.width()
        val y = (betweenY - area.top) / area.height()
        measure(event)
        zoom = (zoom * apart / before).coerceIn(1f, LARGEST_ZOOM)
        val scale = min(width.toFloat() / columns, height / (rows * pixelHeight)) * zoom
        middleX = x - (betweenX - width / 2) / (columns * scale)
        middleY = y - (betweenY - height / 2) / (rows * pixelHeight * scale)
        place()
    }

    override fun onDraw(canvas: Canvas) {
        bitmap?.let { canvas.drawBitmap(it, null, area, paint) } ?: return
        if (lit.first) canvas.light(0, FLOPPY_LIGHT)
        if (lit.second) canvas.light(1, HARD_DISK_LIGHT)
    }

    /**
     * The lights of the disks in use, on the bottom left: green for the
     * floppy and, on its right, red for the hard disks. They are over the
     * screen, not in it, so there is nothing there when a disk is idle.
     */
    private fun Canvas.light(place: Int, color: Int) {
        val density = resources.displayMetrics.density
        val radius = 5 * density
        val x = maxOf(area.left, 0f) + (12 + place * 16) * density
        val y = min(area.bottom, height.toFloat()) - 12 * density
        lamp.color = LIGHT_EDGE
        drawCircle(x, y, radius + 1.5f * density, lamp)
        lamp.color = color
        drawCircle(x, y, radius, lamp)
    }

    // The mouse

    private var pointerX = 0f
    private var pointerY = 0f

    private var lastX = 0f
    private var lastY = 0f
    private var downX = 0f
    private var downY = 0f
    private var downAt = 0L
    private var tapAt = 0L

    /** The finger has not moved enough to mean it. */
    private var isStill = false
    private var isHeld = false

    // What is sent waits its turn in the bridge: the pointer gets to its place
    // before the button goes down, and the button is down long enough to be seen

    private fun hold() {
        removeCallbacks(holdSoon)
        isAboutToHold = false
        isHeld = true
        machine?.button(true)
    }

    /** The button waits a moment, for a second finger to say that it is a pinch. */
    private val holdSoon = Runnable(::hold)
    private var isAboutToHold = false

    private fun release() {
        if (isAboutToHold) hold()
        isAboutToHold = false
        if (!isHeld) return
        isHeld = false
        machine?.button(false)
    }

    /** Lets go of the button, when the touch is not going to end by itself. */
    fun letGo() {
        removeCallbacks(holdSoon)
        isAboutToHold = false
        isHeld = false
        machine?.letGoOfMouse()
    }

    private fun column(x: Float) = (x - area.left) * columns / area.width()
    private fun row(y: Float) = (y - area.top) * rows / area.height()

    private fun pointAt(column: Float, row: Float) {
        pointerX = column.coerceIn(0f, columns - 1f)
        pointerY = row.coerceIn(0f, rows - 1f)
        val x = pointerX.roundToInt().toLong()
        val y = pointerY.roundToInt().toLong()
        machine?.point(x, y)
    }

    private fun moveBy(dx: Float, dy: Float) {
        if (machine?.isPlaced == true) {
            pointAt(pointerX + dx, pointerY + dy)
            follow()
            return
        }
        // What is left of a pixel waits in the pointer for the next time
        pointerX += dx
        pointerY += dy
        val x = pointerX.toInt()
        val y = pointerY.toInt()
        pointerX -= x
        pointerY -= y
        if (x != 0 || y != 0) machine?.push(x.toLong(), y.toLong())
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        val running = machine ?: return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> isPinching = false
            MotionEvent.ACTION_POINTER_DOWN -> if (event.pointerCount == 2) {
                // The first finger was not pointing after all
                letGo()
                tapAt = 0
                isPinching = true
                measure(event)
            }
            MotionEvent.ACTION_MOVE -> if (isPinching && event.pointerCount >= 2) pinch(event)
            // With one finger left there is nothing to measure, and a third
            // that goes is not a pinch from the two others
            MotionEvent.ACTION_POINTER_UP -> apart = 0f
        }
        // Until the last finger is up, for the one that is left not to point
        if (isPinching) return true

        val x = column(event.x)
        val y = row(event.y)

        if (event.actionMasked == MotionEvent.ACTION_DOWN) {
            isStill = true
            downAt = event.eventTime
            downX = x
            downY = y
            lastX = x
            lastY = y
            // The Lisa moves its pointer as well, as when a system starts
            val column = running.pointerX()
            val row = running.pointerY()
            if (column >= 0 && row >= 0 && event.eventTime - tapAt >= DOUBLE_TAP_MS) {
                pointerX = column.toFloat()
                pointerY = row.toFloat()
            }
        }
        if (hypot(x - downX, y - downY) > STILL_PIXELS / zoom) isStill = false

        when {
            // A system that has no pointer to be seen takes no other way
            !running.isPlaced -> touchPushing(event, x, y)
            event.isFromSource(InputDevice.SOURCE_MOUSE) -> touchPointing(event, x, y)
            isTrackpad -> touchPushing(event, x, y)
            else -> touchPointing(event, x, y)
        }

        lastX = x
        lastY = y
        return true
    }

    private fun touchPointing(event: MotionEvent, x: Float, y: Float) {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                /*
                 * The second tap of a double click lands a little way off the
                 * first, which the machine would take for two clicks on two
                 * places: it is put where the first was.
                 */
                val again = event.eventTime - tapAt < DOUBLE_TAP_MS &&
                    abs(x - pointerX) < DOUBLE_TAP_PIXELS && abs(y - pointerY) < DOUBLE_TAP_PIXELS
                if (!again) pointAt(x, y)
                if (event.isFromSource(InputDevice.SOURCE_MOUSE)) {
                    hold()
                } else {
                    isAboutToHold = true
                    postDelayed(holdSoon, PINCH_MS)
                }
            }

            MotionEvent.ACTION_MOVE -> if (!isStill) pointAt(x, y)

            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                release()
                tapAt = if (isStill) event.eventTime else 0
            }
        }
    }

    private fun touchPushing(event: MotionEvent, x: Float, y: Float) {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> if (event.eventTime - tapAt < DOUBLE_TAP_MS) hold()

            MotionEvent.ACTION_MOVE -> if (!isStill) moveBy(x - lastX, y - lastY)

            MotionEvent.ACTION_UP -> {
                val isTap = isStill && event.eventTime - downAt < TAP_MS
                if (isTap && !isHeld) hold()
                tapAt = if (isTap) event.eventTime else 0
                release()
            }

            MotionEvent.ACTION_CANCEL -> release()
        }
    }

    /** The pointer of a mouse plugged in, moving with no button down. */
    override fun onHoverEvent(event: MotionEvent): Boolean {
        val running = machine ?: return false
        val x = column(event.x)
        val y = row(event.y)
        if (event.actionMasked == MotionEvent.ACTION_HOVER_MOVE) {
            if (running.isPlaced) pointAt(x, y) else moveBy(x - lastX, y - lastY)
        }
        lastX = x
        lastY = y
        return true
    }

    private companion object {
        const val FLOPPY_LIGHT = 0xFF20D040.toInt()
        const val HARD_DISK_LIGHT = 0xFFF02820.toInt()
        const val LIGHT_EDGE = 0xFF202020.toInt()

        /** The second finger of a pinch comes sooner than this. */
        const val PINCH_MS = 90L

        const val LARGEST_ZOOM = 5f
        const val FOLLOW_MARGIN_DP = 40

        const val TAP_MS = 250L
        const val DOUBLE_TAP_MS = 350L

        // In pixels of the machine, which are a couple of the screen's
        const val STILL_PIXELS = 4f
        const val DOUBLE_TAP_PIXELS = 12f
    }
}
