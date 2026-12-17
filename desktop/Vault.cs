using System;
using System.IO;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Windows.Forms;
using System.Threading.Tasks;
using System.Text.RegularExpressions;

namespace Axiom {
    public sealed class VaultWindow : Form {
        static readonly Color Ink=Color.FromArgb(17,39,53), Teal=Color.FromArgb(0,108,97),
            Mint=Color.FromArgb(142,237,206), Gray=Color.FromArgb(75,96,108),
            Paper=Color.FromArgb(248,250,249), Line=Color.FromArgb(208,220,219);
        static readonly string[] Titles={"Create recovery key","Protect a file","Recover a file","Practice round"};
        static readonly string[] Intro={
            "On your recovery computer, choose two new files. Share only the public one.",
            "Use the public recipient from the person who will recover this file.",
            "Recover to a new file. The archive and the original file stay untouched.",
            "Try the full recovery cycle with a fictional sample. Nothing is saved."};
        static readonly string[][] Captions={
            new[]{"Private identity   ·   Keep offline","Public recipient   ·   Share this file"},
            new[]{"Original file","Public recipient","New encrypted archive"},
            new[]{"Encrypted archive","Private identity   ·   Select for this recovery only","New recovered file"},
            new string[0]};
        static readonly string[][] Defaults={
            new[]{"recovery.key","recipient.txt"},new[]{"","","protected.age"},new[]{"","","restored.bin"},new string[0]};
        static readonly string[] ActionText={"Create recovery key","Protect file","Recover file","Run practice"};
        static readonly string[] Advice={
            "The private key is unencrypted. Keep it out of cloud folders. Losing your last key can mean permanent data loss.",
            "New files only. Your original stays untouched. Losing the private key can make recovery impossible.",
            "No overwrite or automatic opening. Anyone with the public recipient can create a valid replacement archive.",
            "Practice tests this sample only. Keep your original files and test your own backup separately."};
        static Font Face(float size,bool strong=false,string name="Segoe UI"){
            return new Font(name,size,strong?FontStyle.Bold:FontStyle.Regular,GraphicsUnit.Pixel);
        }
        static Label TextLabel(string value,float size,Color color,bool strong=false){
            return new Label{Text=value,ForeColor=color,Font=Face(size,strong),UseMnemonic=false,TextAlign=ContentAlignment.MiddleLeft};
        }
        static Button Btn(string title,Color back,Color front){
            var b=new Button{Text=title,Font=Face(14,true),BackColor=back,ForeColor=front,FlatStyle=FlatStyle.Flat,Cursor=Cursors.Hand,UseVisualStyleBackColor=false};
            b.FlatAppearance.BorderSize=0;
            return b;
        }
        readonly Panel side=new Panel{BackColor=Ink}, view=new Panel{AutoScroll=true,BackColor=Paper}, body=new Panel{BackColor=Paper};
        readonly Button[] tabs=new Button[4], browse=new Button[3];
        readonly TextBox[] paths=new TextBox[3];
        readonly Label[] captions=new Label[3], steps=new Label[3];
        readonly Label title=TextLabel("",29,Ink,true),intro=TextLabel("",15,Gray),notice=TextLabel("",14,Gray),
            status=TextLabel("",14,Teal,true),tag=TextLabel("",12,Teal,true),
            mark=TextLabel("AXIOM",23,Color.White,true),subtitle=TextLabel("VAULT",12,Mint,true),
            section=TextLabel("WORKSPACE",11,Color.FromArgb(172,192,203),true),
            foot=TextLabel("LOCAL ONLY",12,Mint,true),
            caution=TextLabel("Experimental build\nKeep your original files.",13,Color.FromArgb(196,211,218));
        readonly TextBox digest=new TextBox{ReadOnly=true,BorderStyle=BorderStyle.None,Font=Face(13,false,"Consolas"),ForeColor=Ink,BackColor=Paper,Multiline=true,WordWrap=false,AccessibleName="Full public SHA-256 fingerprint"};
        readonly CheckBox confirm=new CheckBox{Text="I checked the full fingerprint through a separate trusted channel.",Font=Face(14),ForeColor=Ink};
        readonly Button action=Btn("",Teal,Color.White),reset=Btn("Clear",Paper,Teal);
        bool busy,compact;
        int mode;
        string fp="";
        public VaultWindow(){
            Text="AXIOM Vault   ·   Experimental";
            StartPosition=FormStartPosition.CenterScreen;
            ClientSize=new Size(966,696); MinimumSize=new Size(564,460);
            MaximizeBox=true;AutoScaleMode=AutoScaleMode.None;Font=Face(14);
            BackColor=Paper;DoubleBuffered=true;
            Controls.AddRange(new Control[]{side,view});view.Controls.Add(body);
            side.Controls.AddRange(new Control[]{mark,subtitle,section,foot,caution});
            side.Paint+=delegate(object s,PaintEventArgs e){
                var g=e.Graphics;g.SmoothingMode=SmoothingMode.AntiAlias;
                int x=compact?22:27,y=compact?14:35;
                using(var pen=new Pen(Mint,2.6f)){
                    pen.LineJoin=LineJoin.Round;
                    g.DrawPolygon(pen,new[]{new Point(x+16,y),new Point(x+32,y+9),new Point(x+32,y+27),new Point(x+16,y+36),new Point(x,y+27),new Point(x,y+9)});
                    g.DrawLines(pen,new[]{new Point(x+7,y+24),new Point(x+16,y+9),new Point(x+25,y+24)});
                    g.DrawLine(pen,x+13,y+22,x+19,y+22);
                }
            };
            for(int i=0;i<4;i++){
                int index=i;
                var b=tabs[i]=Btn(Titles[i],Ink,Color.White);
                b.AccessibleName=Titles[i];b.Name="task"+i;b.TabIndex=i;
                b.FlatAppearance.MouseOverBackColor=Color.FromArgb(39,74,85);
                b.Click+=delegate{Page(index);};
                side.Controls.Add(b);
            }
            body.Controls.AddRange(new Control[]{tag,title,intro,notice,status,digest,confirm,action,reset});
            string[] guide={"01     Generate a sample and a one-time recovery key.",
                            "02     Encrypt 131,073 bytes with the hybrid public recipient.",
                            "03     Recover and compare every byte with the sample."};
            for(int i=0;i<3;i++){
                int index=i;
                captions[i]=TextLabel("",13,Ink,true);
                paths[i]=new TextBox{ReadOnly=true,BackColor=Color.White,ForeColor=Gray,BorderStyle=BorderStyle.FixedSingle,Font=Face(15),AutoSize=false,TabIndex=i*2+1,Name="path"+i};
                browse[i]=Btn("Choose…",Color.White,Teal);
                browse[i].FlatAppearance.BorderSize=1;browse[i].FlatAppearance.BorderColor=Line;
                browse[i].TabIndex=i*2;browse[i].Name="choose"+i;
                browse[i].Click+=async delegate{await Choose(index);};
                steps[i]=TextLabel(guide[i],15,Ink,true);
                steps[i].BackColor=Color.FromArgb(232,243,240);steps[i].Padding=new Padding(14,0,10,0);
                body.Controls.AddRange(new Control[]{captions[i],paths[i],browse[i],steps[i]});
            }
            digest.TabIndex=6;confirm.TabIndex=7;action.TabIndex=8;reset.TabIndex=9;
            confirm.Name="confirm";action.Name="run";reset.Name="reset";digest.Name="fingerprint";status.Name="status";
            confirm.CheckedChanged+=delegate{Ready();};
            action.Click+=async delegate{await Submit();};
            reset.Click+=delegate{Page(mode);};
            FormClosing+=delegate(object sender,FormClosingEventArgs e){if(busy&&e.CloseReason==CloseReason.UserClosing)e.Cancel=true;};
            Resize+=delegate{Arrange();};
            Page(0);
        }

        protected override bool ProcessCmdKey(ref Message msg,Keys key){
            if(key==Keys.Escape){if(!busy)Page(mode);return true;}
            if(key>= (Keys.Control|Keys.D1)&&key<=(Keys.Control|Keys.D4)){
                if(!busy)Page((int)key-(int)(Keys.Control|Keys.D1));
                return true;
            }
            return base.ProcessCmdKey(ref msg,key);
        }
        void Page(int which){
            if(busy)return;
            mode=which;fp="";confirm.Checked=false;confirm.Visible=mode==1;
            status.Text="";status.ForeColor=Teal;title.Text=Titles[mode];intro.Text=Intro[mode];
            tag.Text=mode==3?"GUIDED PRACTICE    /    IN MEMORY":"LOCAL VAULT    /    0"+(mode+1);
            action.Text=ActionText[mode];notice.Text=Advice[mode];
            for(int i=0;i<4;i++){
                tabs[i].BackColor=i==mode?Color.FromArgb(27,77,81):Ink;
                tabs[i].ForeColor=i==mode?Mint:Color.FromArgb(221,231,234);
            }
            for(int i=0;i<3;i++){
                paths[i].Clear();
                bool show=i<Captions[mode].Length;
                paths[i].Visible=browse[i].Visible=captions[i].Visible=show;
                steps[i].Visible=mode==3;
                if(show){
                    captions[i].Text=paths[i].AccessibleName=Captions[mode][i];
                    browse[i].AccessibleName="Choose "+Captions[mode][i];
                }
            }
            view.AutoScrollPosition=Point.Empty;
            Ready();Arrange();
        }
        void Ready(){
            bool ok=!busy;
            for(int i=0;i<Captions[mode].Length;i++)ok&=paths[i].Text.Length>0;
            confirm.Enabled=!busy&&fp.Length==64;
            action.Enabled=ok&&(mode!=1||confirm.Checked&&fp.Length==64);
            action.BackColor=action.Enabled?Teal:Color.FromArgb(219,228,227);
        }
        void Arrange(){
            compact=ClientSize.Width<875;
            int sw=compact?0:228,top=compact?115:0;
            side.SetBounds(0,0,compact?ClientSize.Width:sw,compact?top:ClientSize.Height);
            view.SetBounds(sw,top,ClientSize.Width-sw,ClientSize.Height-top);
            mark.SetBounds(compact?67:73,compact?12:26,108,33);
            subtitle.SetBounds(compact?166:75,compact?16:56,84,20);
            section.Visible=caution.Visible=!compact;
            section.SetBounds(27,118,165,23);
            foot.SetBounds(compact?ClientSize.Width-123:27,compact?22:ClientSize.Height-112,113,22);
            caution.SetBounds(27,ClientSize.Height-88,186,56);
            string[] shortNames={"Create key","Protect","Recover","Practice"};
            for(int i=0;i<4;i++){
                tabs[i].Text=compact?shortNames[i]:Titles[i];
                tabs[i].TextAlign=compact?ContentAlignment.MiddleCenter:ContentAlignment.MiddleLeft;
                tabs[i].Padding=new Padding(compact?0:9,0,0,0);
                int tw=(ClientSize.Width-24)/4;
                if(compact)tabs[i].SetBounds(12+i*tw,62,tw,43);
                else tabs[i].SetBounds(13,154+53*i,202,47);
            }
            side.Invalidate();
            int pad=compact?22:36;
            int w=Math.Min(740,view.Width-2*pad-18);
            int y=compact?17:29;
            tag.SetBounds(0,y,w,20);y+=25;
            title.SetBounds(0,y,w,44);y+=45;
            intro.SetBounds(0,y,w,44);y+=57;
            for(int i=0;i<3;i++){
                if(mode==3){steps[i].SetBounds(0,y,w,56);y+=68;}
                else if(i<Captions[mode].Length){
                    captions[i].SetBounds(0,y,w,20);y+=24;
                    paths[i].SetBounds(0,y+1,w-119,33);
                    browse[i].SetBounds(w-108,y,108,35);y+=48;
                }
            }
            digest.Visible=mode==1||fp!="";
            if(mode==1||fp!=""){
                digest.Text=fp==""?"SHA-256  ·  Choose a public recipient to see its fingerprint.":fp.Length==64&&w<500?fp.Substring(0,32)+"\r\n"+fp.Substring(32):fp;
                digest.SetBounds(0,y+2,w,w<500?36:23);y+=w<500?41:28;
            }else digest.Clear();
            if(mode==1){confirm.SetBounds(0,y,w,38);y+=43;}
            notice.SetBounds(0,y,w,51);y+=60;
            action.SetBounds(0,y,211,45);reset.SetBounds(221,y,82,45);y+=52;
            status.SetBounds(0,y,w,58);y+=75;
            body.Size=new Size(w,y);
            body.Location=new Point(Math.Max(pad,(view.ClientSize.Width-w)/2),view.AutoScrollPosition.Y);
            view.AutoScrollMinSize=new Size(0,y);
        }
        async Task Choose(int index){
            if(busy)return;
            string suggested=Defaults[mode][index];
            try{
                string value=Picker.Select(this,suggested!="",Captions[mode][index],suggested);
                if(value!=null)await SelectPath(index,value);
            }catch(Exception){ShowStatus("Windows could not open the file dialog. Try again.",true);}
        }
        async Task SelectPath(int i,string value){
            if(busy||value==null)return;
            status.Text="";
            paths[i].Text=value;
            paths[i].SelectionStart=value.Length;
            paths[i].ScrollToCaret();
            if(mode==0){fp="";Arrange();}
            if(mode==1&&i==1){
                fp="";confirm.Checked=false;
                await Work(async delegate{
                    fp=await GetFingerprint(Bridge.Run("fingerprint",value));
                    ShowStatus("Compare every SHA-256 digit with the recipient before protecting.",false);
                });
            }
            Ready();
        }
        static async Task<string> GetFingerprint(Task<string> call){
            string s=await call;
            if(!Regex.IsMatch(s,"^[0-9a-f]{64}$"))throw new InvalidDataException("Could not read the public fingerprint.");
            return s;
        }
        void ShowStatus(string message,bool bad){
            status.ForeColor=bad?Color.FromArgb(162,51,43):Teal;
            status.Text=message.Replace("\n"," ");
        }
        async Task Work(Func<Task> job){
            busy=true;side.Enabled=reset.Enabled=false;
            foreach(var b in browse)b.Enabled=false;
            Ready();ShowStatus("Working locally…",false);
            try{await job();}
            catch(InvalidDataException ex){ShowStatus(ex.Message,true);}
            catch(Exception){ShowStatus("Cannot run the local helper. Keep both executables together.",true);}
            finally{
                busy=false;side.Enabled=reset.Enabled=true;
                foreach(var b in browse)b.Enabled=true;
                Ready();Arrange();
                if(status.Text.Length>0)view.ScrollControlIntoView(status);
            }
        }
        async Task Submit(){
            if(!action.Enabled||busy)return;
            await Work(async delegate{
                string a=paths[0].Text,b=paths[1].Text,c=paths[2].Text;
                if(mode==0){
                    try{
                        fp=await GetFingerprint(Bridge.Run("init",a,b));
                        ShowStatus("Key created. Share the public file and verify the SHA-256 fingerprint above independently.",false);
                    }finally{paths[0].Clear();}
                }else if(mode==1){
                    try{ShowStatus(await Bridge.Run("seal",a,b,fp,c),false);paths[2].Clear();}
                    finally{confirm.Checked=false;}
                }else if(mode==2){
                    try{ShowStatus(await Bridge.Run("open",a,b,c),false);paths[2].Clear();}
                    finally{paths[1].Clear();}
                }else ShowStatus(await Bridge.Run("practice"),false);
            });
        }
    }
    class Program {
        [STAThread] static void Main(){
            Application.EnableVisualStyles();
            Application.SetCompatibleTextRenderingDefault(false);
            Application.Run(new VaultWindow());
        }
    }
}


