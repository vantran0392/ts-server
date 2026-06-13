using System;
using System.Collections.Generic;
using System.Text;
using System.Drawing;
using System.Windows.Forms;

namespace Server_TS_Online
{
    public class Logger
    {
        static Font font = new Font("Tahoma", 10, FontStyle.Regular);
        static RichTextBox rtb;
        static int ChkRow = 1000;
        public Logger(RichTextBox text)
        {
            rtb = text;
        }

        public delegate void LogServerDelegate(string text);
        public static void Log(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new LogServerDelegate(Log), new object[] { text });
                return;
            }
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.ForestGreen;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0,50);
            }
        }
        public delegate void LogSysMsgDelegate(string text);
        public static void SystemMessage(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new LogSysMsgDelegate(Log), new object[] { text });
                return;
            }
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.SkyBlue;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
        }
        public delegate void LogSysWarnDelegate(string text);
        public static void SystemWarning(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new LogSysWarnDelegate(Log), new object[] { text });
                return;
            }
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.OrangeRed;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
        }
        public delegate void LogSysPackDelegate(string text);
        public static void SystemPacket(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new LogSysPackDelegate(Log), new object[] { text });
                return;
            }
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.Yellow;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
        }
        public delegate void LogErrorDelegate(string text);
        public static void Error(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new LogErrorDelegate(Error), new object[] { text });
                return;
            }
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.Red;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
        }

        public delegate void DebugDelegate(string text);
        public static void Debug(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new DebugDelegate(Debug), new object[] { text });
                return;
            }
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.Lavender;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
        }

        public delegate void C2SDelegate(string text);
        public static void C2S(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new C2SDelegate(C2S), new object[] { text });
                return;
            }
            font = new Font("Tahoma", 10, FontStyle.Bold);
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.DarkBlue;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
        }

        public delegate void S2CDelegate(string text);
        public static void S2C(string text)
        {
            if (rtb.InvokeRequired)
            {
                rtb.Invoke(new S2CDelegate(S2C), new object[] { text });
                return;
            }
            font = new Font("Tahoma", 10, FontStyle.Bold);
            int ilent = rtb.Text.Length;
            rtb.AppendText(String.Format("{0}{1}", text, Environment.NewLine));
            rtb.Select(ilent, text.Length + 1);
            rtb.SelectionFont = font;
            rtb.SelectionColor = Color.DarkBlue;
            rtb.Select(ilent, 0);
            rtb.ScrollToCaret();
            if (rtb.Lines.Length > ChkRow)
            {
                rtb.Text.Remove(0, 50);
            }
            //rtb.AppendText(String.Format("[{0}] {1}{2}", DateTime.Now.ToString("dd/MM/yyyy hh:mm:ss tt"), text, Environment.NewLine));
        }
    }
}
