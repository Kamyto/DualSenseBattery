// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Linq;

namespace DualSenseBattery
{
    /// <summary>The drawings of the panel: ring segments, controller and small icons.</summary>
    internal static class PanelShapes
    {
        private const float IconBox = 16; // the icons were designed in a box of this size

        // The outline of the controller: a start point, then curves with two control points and an end point each.
        private static readonly float[] s_pad =
        {
            10.9f, 69.3f,
            2.2f, 68.2f, -1.5f, 58.4f, 0.6f, 41.9f,
            1.9f, 31.1f, 5.1f, 19.9f, 9.3f, 11.2f,
            12.5f, 4.6f, 17.8f, 0.7f, 24.2f, 0.1f,
            28.1f, -0.2f, 31.1f, 0.7f, 36.1f, 3.8f,
            38f, 5f, 37.6f, 4.9f, 39.5f, 4.8f,
            46f, 4.3f, 58.7f, 4.4f, 61.8f, 4.8f,
            62.1f, 4.9f, 62.4f, 4.7f, 64.1f, 3.7f,
            68.6f, 0.9f, 70.9f, 0.1f, 74.3f, 0.1f,
            81.5f, 0.1f, 87.1f, 3.9f, 90.7f, 11.2f,
            94.9f, 19.9f, 98.1f, 31.1f, 99.5f, 42.4f,
            101.5f, 59f, 97.3f, 69.2f, 88.3f, 69.2f,
            83.4f, 69.2f, 79.6f, 65.4f, 74.4f, 55.3f,
            72.2f, 51.1f, 71.7f, 50.4f, 70.4f, 49.6f,
            69.1f, 48.8f, 70.6f, 48.8f, 50f, 48.8f,
            29.4f, 48.8f, 30.9f, 48.8f, 29.6f, 49.6f,
            28.3f, 50.4f, 27.8f, 51.1f, 26.1f, 54.4f,
            22.7f, 60.9f, 21.1f, 63.4f, 18.4f, 66f,
            16.2f, 68.2f, 13.3f, 69.6f, 11.4f, 69.4f,
            11.4f, 69.3f, 11.1f, 69.3f, 10.9f, 69.3f
        };

        // The box around the outline.
        private const float PadBoxWidth = 104;
        private const float PadBoxHeight = 74;
        private const float PadMargin = 2;

        public static float GetPadHeight(float width) => width * PadBoxHeight / PadBoxWidth;

        public static void DrawPad(Graphics graphics, Color color, float x, float y, float width)
        {
            float unit = width / PadBoxWidth;
            using (var path = new GraphicsPath(FillMode.Winding))
            {
                path.AddBeziers(ToPoints(s_pad, x + PadMargin * unit, y + PadMargin * unit, unit));
                path.CloseFigure();
                Fill(graphics, path, color);
            }
        }

        /// <summary>
        /// Draws a piece of the ring as a single shape (outer arc, rounded end, inner arc, rounded start),
        /// so a translucent color has no overlaps.
        /// </summary>
        public static void DrawSegment(Graphics graphics, Color color, float x, float y, float radius, float thickness, float start, float sweep)
        {
            float outer = radius + thickness / 2;
            float inner = radius - thickness / 2;
            using (var path = new GraphicsPath(FillMode.Winding))
            {
                path.AddArc(x - outer, y - outer, 2 * outer, 2 * outer, start, sweep);
                AddEnd(start + sweep, start + sweep);
                path.AddArc(x - inner, y - inner, 2 * inner, 2 * inner, start + sweep, -sweep);
                AddEnd(start, start + 180);
                path.CloseFigure();
                Fill(graphics, path, color);

                void AddEnd(float position, float startAngle)
                {
                    double angle = position * Math.PI / 180;
                    path.AddArc(x + radius * (float)Math.Cos(angle) - thickness / 2, y + radius * (float)Math.Sin(angle) - thickness / 2,
                        thickness, thickness, startAngle, 180);
                }
            }
        }

        public static void DrawBluetooth(Graphics graphics, Color color, float x, float y, float size)
        {
            float unit = size / IconBox;
            using (var path = new GraphicsPath(FillMode.Winding))
            {
                path.AddLines(ToPoints(new[] { 4.5f, 4.8f, 11, 10.8f, 8, 13.5f, 8, 2.5f, 11, 5.2f, 4.5f, 11.2f }, x, y, unit));
                Stroke(graphics, path, color, 1.4f * unit);
            }
        }

        public static void DrawUsb(Graphics graphics, Color color, float x, float y, float size)
        {
            float unit = size / IconBox;
            using (var arrow = new GraphicsPath(FillMode.Winding))
            {
                arrow.AddLines(ToPoints(new[] { 6.5f, 3.6f, 8, 1.2f, 9.5f, 3.6f }, x, y, unit));
                arrow.CloseFigure();
                Fill(graphics, arrow, color);
                Stroke(graphics, arrow, color, 0.6f * unit);
            }
            using (var lines = new GraphicsPath(FillMode.Winding))
            {
                lines.AddLines(ToPoints(new[] { 8, 3.2f, 8, 12 }, x, y, unit));
                lines.StartFigure();
                lines.AddLines(ToPoints(new[] { 8, 8.6f, 4.8f, 7, 4.8f, 5.6f }, x, y, unit));
                lines.StartFigure();
                lines.AddLines(ToPoints(new[] { 8, 10, 11.2f, 8.4f, 11.2f, 7 }, x, y, unit));
                Stroke(graphics, lines, color, 1.3f * unit);
            }
            using (var brush = new SolidBrush(color))
            {
                graphics.FillRectangle(brush, x + 3.8f * unit, y + 3.8f * unit, 2 * unit, 2 * unit);
                FillCircle(11.2f, 5.9f, 1.1f);
                FillCircle(8, 13.2f, 1.7f);

                void FillCircle(float centerX, float centerY, float radius) => graphics.FillEllipse(brush,
                    x + (centerX - radius) * unit, y + (centerY - radius) * unit, 2 * radius * unit, 2 * radius * unit);
            }
        }

        public static void DrawBolt(Graphics graphics, Color color, float x, float y, float size)
        {
            float unit = size / IconBox;
            using (var path = new GraphicsPath(FillMode.Winding))
            {
                path.AddLines(ToPoints(new[] { 9.4f, 1.2f, 3.6f, 9.1f, 7.4f, 9.1f, 6.4f, 14.8f, 12.4f, 6.8f, 8.6f, 6.8f }, x, y, unit));
                path.CloseFigure();
                Fill(graphics, path, color);
                Stroke(graphics, path, color, 0.8f * unit);
            }
        }

        private static PointF[] ToPoints(float[] values, float x, float y, float unit) =>
            Enumerable.Range(0, values.Length / 2)
                .Select(i => new PointF(x + values[2 * i] * unit, y + values[2 * i + 1] * unit)).ToArray();

        private static void Fill(Graphics graphics, GraphicsPath path, Color color)
        {
            using (var brush = new SolidBrush(color))
            {
                graphics.FillPath(brush, path);
            }
        }

        private static void Stroke(Graphics graphics, GraphicsPath path, Color color, float width)
        {
            using (var pen = new Pen(color, width) { StartCap = LineCap.Round, EndCap = LineCap.Round, LineJoin = LineJoin.Round })
            {
                graphics.DrawPath(pen, path);
            }
        }
    }
}
