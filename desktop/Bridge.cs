using System;
using System.IO;
using System.Diagnostics;
using System.Text;
using System.Threading.Tasks;

namespace Axiom {
    internal static class Bridge {
        public static Task<string> Run(params string[] fields) {
            return Task.Run(async delegate {
                string folder=AppDomain.CurrentDomain.BaseDirectory;
                var info=new ProcessStartInfo(Path.Combine(folder,"axiom.exe"),"--desktop"){
                    WorkingDirectory=folder,UseShellExecute=false,CreateNoWindow=true,
                    RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true,
                    StandardOutputEncoding=Encoding.UTF8,StandardErrorEncoding=Encoding.UTF8
                };
                using(var child=Process.Start(info)){
                    byte[] request=new UTF8Encoding(false,true).GetBytes(string.Join("\0",fields));
                    var stdout=child.StandardOutput.ReadToEndAsync();
                    var stderr=child.StandardError.ReadToEndAsync();
                    using(var stream=child.StandardInput.BaseStream){
                        await stream.WriteAsync(request,0,request.Length);
                    }
                    string output=(await stdout).Trim(),error=(await stderr).Trim();
                    child.WaitForExit();
                    if(child.ExitCode!=0) throw new InvalidDataException(error.Length>0?error:"Operation failed. Check the selected files.");
                    return output;
                }
            });
        }
    }
}
