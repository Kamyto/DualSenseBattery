// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Drawing.Text;

namespace DualSenseBattery
{
    /// <summary>
    /// Draws the panel: a ring of 10 segments with the controller in the middle, then the name of the controller
    /// and the value. All sizes are in pixels at 96 dpi and grow with the scale of the monitor.
    /// </summary>
    internal sealed class PanelPainter : IDisposable
    {
        public const int Width = 280;
        public const int Height = 250;

        private const int SegmentCount = 10;
        private const float RingSize = 152;
        private const float RingTop = 18;
        private const float RingBox = 168; // the ring was designed in a box of this size
        private const float RingRadius = 66 * RingSize / RingBox;
        private const float RingThickness = 12 * RingSize / RingBox;
        private const float SegmentGap = 5; // degrees
        private const float PadWidth = 58;
        private const float NameMiddle = 192;
        private const float ValueMiddle = 219;
        private const float HangingGap = 6; // between a text and what hangs on its left

        private readonly float _scale;
        private readonly Font _nameFont;
        private readonly Font _valueFont;
        private readonly StringFormat _format;

        public PanelPainter(float scale)
        {
            _scale = scale;
            _nameFont = CreateFont(15 * scale, FontStyle.Regular, "Segoe UI Variable Text", "Segoe UI");
            _valueFont = CreateFont(20 * scale, FontStyle.Bold, "Segoe UI Variable Text Semibold", "Segoe UI Semibold");
            _format = new StringFormat(StringFormat.GenericTypographic)
            {
                FormatFlags = StringFormatFlags.MeasureTrailingSpaces | StringFormatFlags.NoWrap
            };
        }

        /// <summary>The index of the segment that blinks, the 10% step in progress, or -1 if none does.</summary>
        public static int GetPulsingSegment(BatteryStatus status)
        {
            bool isMoving = status.Kind == StatusKind.Discharging || status.Kind == StatusKind.Charging;
            return isMoving && status.Percent < 100 ? status.Percent / 10 : -1;
        }

        public void Dispose()
        {
            _nameFont.Dispose();
            _valueFont.Dispose();
            _format.Dispose();
        }

        /// <param name="pulse">The opacity of the segment that blinks, from 0 to 1.</param>
        /// <param name="isTransparent">Leaves the background empty, so that the acrylic of the window shows through.</param>
        public void Draw(Graphics graphics, BatteryStatus status, PanelTheme theme, double pulse, bool isTransparent)
        {
            graphics.SmoothingMode = SmoothingMode.AntiAlias;
            graphics.PixelOffsetMode = PixelOffsetMode.Half;
            // ClearType needs an opaque background.
            graphics.TextRenderingHint = isTransparent ? TextRenderingHint.AntiAliasGridFit : TextRenderingHint.ClearTypeGridFit;
            graphics.Clear(isTransparent ? Color.Transparent : theme.Background);

            float center = Width / 2f * _scale;
            DrawRing(graphics, status, theme, pulse, center, (RingTop + RingSize / 2) * _scale);

            float padWidth = PadWidth * _scale;
            PanelShapes.DrawPad(graphics, status.Kind == StatusKind.Disconnected ? theme.SecondText : theme.Text,
                center - padWidth / 2, (RingTop + RingSize / 2) * _scale - PanelShapes.GetPadHeight(padWidth) / 2, padWidth);

            DrawName(graphics, status, theme, center);
            DrawValue(graphics, status, theme, center);
        }

        private void DrawRing(Graphics graphics, BatteryStatus status, PanelTheme theme, double pulse, float x, float y)
        {
            // The rounded ends stick out of the arc by half its thickness.
            float end = (float)(RingThickness / 2 / RingRadius * 180 / Math.PI);
            float step = 360f / SegmentCount;
            int pulsing = GetPulsingSegment(status);
            for (int i = 0; i < SegmentCount; i++)
            {
                Color color = GetSegmentColor(i, status, theme);
                if (i == pulsing)
                {
                    color = Color.FromArgb((int)(255 * pulse), color);
                }
                PanelShapes.DrawSegment(graphics, color, x, y, RingRadius * _scale, RingThickness * _scale,
                    -90 + i * step + SegmentGap / 2 + end, step - SegmentGap - 2 * end);
            }
        }

        private static Color GetSegmentColor(int index, BatteryStatus status, PanelTheme theme)
        {
            switch (status.Kind)
            {
                case StatusKind.Full: return theme.Charging;
                case StatusKind.Error: return theme.Error;
                case StatusKind.Discharging when index <= status.Percent / 10: return theme.Levels[status.ColorIndex];
                case StatusKind.Charging when index <= status.Percent / 10: return theme.Charging;
                default: return theme.Track;
            }
        }

        private void DrawName(Graphics graphics, BatteryStatus status, PanelTheme theme, float center)
        {
            float middle = NameMiddle * _scale;
            float left = DrawCentered(graphics, _nameFont, status.Name, center, middle, theme.SecondText);
            float size = 16 * _scale;
            float x = left - HangingGap * _scale - size;
            if (status.Kind == StatusKind.Disconnected)
            {
                return;
            }
            if (status.IsBluetooth)
            {
                PanelShapes.DrawBluetooth(graphics, theme.SecondText, x, middle - size / 2, size);
            }
            else
            {
                PanelShapes.DrawUsb(graphics, theme.SecondText, x, middle - size / 2, size);
            }
        }

        private void DrawValue(Graphics graphics, BatteryStatus status, PanelTheme theme, float center)
        {
            float middle = ValueMiddle * _scale;
            float left = DrawCentered(graphics, _valueFont, GetValue(status), center, middle, theme.Text) - HangingGap * _scale;
            if (status.Kind == StatusKind.Charging)
            {
                float size = 18 * _scale;
                PanelShapes.DrawBolt(graphics, theme.Text, left - size, middle - size / 2, size);
            }
            else if (status.Kind == StatusKind.Discharging && status.Remaining != null)
            {
                const string About = "~ ";
                Draw(graphics, _valueFont, About, left - Measure(graphics, _valueFont, About).Width, middle, theme.Text);
            }
        }

        private static string GetValue(BatteryStatus status)
        {
            switch (status.Kind)
            {
                case StatusKind.Disconnected: return "Disconnected";
                case StatusKind.Full: return "Fully Charged";
                case StatusKind.Error: return "Charging Error";
                default:
                    return status.Remaining is TimeSpan remaining ? BatteryStatus.Format(remaining)
                        : status.Kind == StatusKind.Charging ? "Charging" : "~:~";
            }
        }

        /// <summary>Returns the left edge of the text.</summary>
        private float DrawCentered(Graphics graphics, Font font, string text, float center, float middle, Color color)
        {
            float left = center - Measure(graphics, font, text).Width / 2;
            Draw(graphics, font, text, left, middle, color);
            return left;
        }

        private void Draw(Graphics graphics, Font font, string text, float left, float middle, Color color)
        {
            float height = Measure(graphics, font, text).Height;
            using (var brush = new SolidBrush(color))
            {
                graphics.DrawString(text, font, brush, new RectangleF(left, middle - height / 2, 10000, height), _format);
            }
        }

        private SizeF Measure(Graphics graphics, Font font, string text) =>
            graphics.MeasureString(text, font, new SizeF(10000, 10000), _format);

        private static Font CreateFont(float size, FontStyle fallbackStyle, params string[] names)
        {
            foreach (string name in names)
            {
                try
                {
                    using (var family = new FontFamily(name))
                    {
                        return new Font(family, size, FontStyle.Regular, GraphicsUnit.Pixel);
                    }
                }
                catch (ArgumentException)
                {
                    // This font is not installed: try the next one.
                }
            }
            return new Font(FontFamily.GenericSansSerif, size, fallbackStyle, GraphicsUnit.Pixel);
        }
    }
}
