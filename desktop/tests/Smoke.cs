using System;
using System.IO;
using System.Text;
using System.Drawing;
using System.Reflection;
using System.Runtime.InteropServices;
using System.Threading.Tasks;
using System.Windows.Forms;
using Axiom;

class Smoke {
    static VaultWindow form;
    static string folder;
    static int exitCode=1;
    static Control Find(string name){return form.Controls.Find(name,true)[0];}
    static void Require(bool value,string msg){if(!value)throw new Exception(msg);}
    static object Call(string name,params object[] args){
        return typeof(VaultWindow).GetMethod(name,BindingFlags.Instance|BindingFlags.NonPublic).Invoke(form,args);
    }
    static void Key(Keys key){
        Require((bool)Call("ProcessCmdKey",new Message(),key),"shortcut not handled");
    }
    static string FilePath(string name){return Path.Combine(folder,name);}
    static Task Set(int i,string s){return (Task)Call("SelectPath",i,FilePath(s));}
    static Task Submit(){return (Task)Call("Submit");}
    static void Shot(string name){
        using(var image=new Bitmap(form.Width,form.Height)){
            form.DrawToBitmap(image,new Rectangle(Point.Empty,form.Size));
            image.Save(FilePath(name+".png"));
        }
    }
    delegate bool EnumProc(IntPtr h,IntPtr p);
    [DllImport("user32.dll")]static extern bool EnumThreadWindows(uint thread,EnumProc callback,IntPtr p);
    [DllImport("kernel32.dll")]static extern uint GetCurrentThreadId();
    [DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern int GetClassName(IntPtr h,StringBuilder text,int n);
    [DllImport("user32.dll")]static extern bool PostMessage(IntPtr h,uint msg,IntPtr w,IntPtr l);
    // Cancel only our own thread's standard common dialog.
    static void CancelDialog(int index){
        bool seen=false;int ticks=0;
        using(var timer=new Timer{Interval=180}){
            timer.Tick+=delegate{
                ticks++;
                EnumThreadWindows(GetCurrentThreadId(),delegate(IntPtr h,IntPtr data){
                    var sb=new StringBuilder(128);GetClassName(h,sb,128);
                    if(sb.ToString()=="#32770"&&h!=form.Handle){
                        seen=true;PostMessage(h,0x10,IntPtr.Zero,IntPtr.Zero);
                    }
                    return true;
                },IntPtr.Zero);
                if(ticks>65)Environment.Exit(3);
            };
            timer.Start();
            ((Button)Find("choose"+index)).PerformClick();
            timer.Stop();
        }
        Require(seen&&Find("path"+index).Text==""&&Find("status").Text=="","dialog did not cancel cleanly");
    }
    [DllImport("user32.dll")]static extern bool EnumChildWindows(IntPtr parent,EnumProc callback,IntPtr p);
    [DllImport("user32.dll")]static extern int GetDlgCtrlID(IntPtr h);
    [DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern IntPtr SendMessage(IntPtr h,uint msg,IntPtr w,string l);
    static void AcceptDialog(int index,string name){
        int ticks=0;
        string path=FilePath(name);
        using(var timer=new Timer{Interval=420}){
            timer.Tick+=delegate{
                ticks++;
                EnumThreadWindows(GetCurrentThreadId(),delegate(IntPtr h,IntPtr data){
                    var sb=new StringBuilder(128);GetClassName(h,sb,128);
                    if(sb.ToString()=="#32770"&&h!=form.Handle){
                        if(ticks>10){PostMessage(h,0x10,IntPtr.Zero,IntPtr.Zero);return true;}
                        EnumChildWindows(h,delegate(IntPtr edit,IntPtr user){
                            var cls=new StringBuilder(128);GetClassName(edit,cls,128);
                            
                            if(cls.ToString()=="Edit"&&(GetDlgCtrlID(edit)==1001||GetDlgCtrlID(edit)==1148)){
                                SendMessage(edit,0xC,IntPtr.Zero,path);
                                PostMessage(h,0x111,(IntPtr)1,IntPtr.Zero);
                                return false;
                            }
                            return true;
                        },IntPtr.Zero);
                    }
                    return true;
                },IntPtr.Zero);
                if(ticks>30)Environment.Exit(4);
            };
            timer.Start();
            ((Button)Find("choose"+index)).PerformClick();
            timer.Stop();
        }
        Require(String.Equals(Find("path"+index).Text,path,StringComparison.OrdinalIgnoreCase),"dialog selection failed "+Find("status").Text);
    }
    static async void Test(object sender,EventArgs args){
        try {
            await Task.Delay(100);
            Shot("wide");
            Require(!Find("run").Enabled,"invalid initial state");
            CancelDialog(0);
            Console.WriteLine("PASS native Save dialog cancellation");
            AcceptDialog(0,"private.key");AcceptDialog(1,"public.txt");await Submit();
            Require(Find("fingerprint").Text.Length==64&&Find("path0").Text=="","key creation");
            Console.WriteLine("PASS key creation and path reset");
            Key(Keys.Control|Keys.D2);
            CancelDialog(0);
            Console.WriteLine("PASS native Open dialog cancellation");
            File.WriteAllText(FilePath("fiction.txt"),"Synthetic test "+Guid.NewGuid().ToString());
            await Set(1,"fiction.txt");
            Require(!Find("run").Enabled&&Find("status").Text.Contains("canonical"),"malformed recipient");
            Key(Keys.Escape);
            Require(Find("path1").Text=="","escape did not clear");
            form.ClientSize=new Size(558,500);
            await Task.Delay(60);
            Shot("narrow");
            Require(Find("choose0").Visible&&Find("choose2").Width>70,"narrow layout");
            AcceptDialog(0,"fiction.txt");await Set(1,"public.txt");await Set(2,"archive.age");
            Require(!Find("run").Enabled,"unconfirmed seal");
            ((CheckBox)Find("confirm")).Checked=true;
            Require(Find("run").Enabled,"verified seal unavailable");
            await Submit();
            Require(Find("status").Text.Contains("Encrypted successfully")&&File.Exists(FilePath("archive.age")),"seal");
            Console.WriteLine("PASS keyboard, narrow layout, invalid key and seal");
            form.ClientSize=new Size(966,696);
            Key(Keys.Control|Keys.D1);await Set(0,"other.key");await Set(1,"other.txt");await Submit();
            Key(Keys.Control|Keys.D3);
            await Set(0,"archive.age");await Set(1,"other.key");await Set(2,"restored.txt");await Submit();
            Require(!File.Exists(FilePath("restored.txt"))&&Find("path1").Text==""&&Find("status").Text.Contains("failed"),"wrong key");
            await Set(1,"private.key");await Submit();
            Require(File.ReadAllText(FilePath("restored.txt"))==File.ReadAllText(FilePath("fiction.txt")),"restore");
            Require(Find("path1").Text=="","key path retained");
            Console.WriteLine("PASS wrong key, recovery and clear");
            Key(Keys.Control|Keys.D4);
            await Submit();
            Require(Find("status").Text.Contains("Recovery tested"),"practice");
            Shot("practice");
            Console.WriteLine("PASS sample practice");
            exitCode=0;
        }catch(Exception ex){
            Console.Error.WriteLine("FAIL "+(ex.GetType()==typeof(Exception)?ex.Message:ex.GetType().Name));
        }finally{form.Close();}
    }
    [STAThread]static int Main(string[] args){
        folder=args[0];
        Application.EnableVisualStyles();Application.SetCompatibleTextRenderingDefault(false);
        form=new VaultWindow();
        form.Shown+=Test;
        Application.Run(form);
        return exitCode;
    }
}




