using System;
using System.Runtime.InteropServices;
using System.Windows.Forms;

namespace Axiom {
    // Native common item dialog. No shell execution, remembered selection,
    // automatic link resolution, save probes or recent-document shortcut.
    internal static class Picker {
        [ComImport, Guid("42f85136-db7e-439c-85f1-e4075d135fc8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
        interface IFileDialog {
            [PreserveSig] int Show(IntPtr owner);
            void SetFileTypes(uint n,IntPtr list);
            void SetFileTypeIndex(uint i);
            void GetFileTypeIndex(out uint i);
            void Advise(IntPtr sink,out uint cookie);
            void Unadvise(uint cookie);
            void SetOptions(uint opts);
            void GetOptions(out uint opts);
            void SetDefaultFolder(IntPtr folder);
            void SetFolder(IntPtr folder);
            void GetFolder(out IntPtr folder);
            void GetCurrentSelection(out IntPtr item);
            void SetFileName([MarshalAs(UnmanagedType.LPWStr)]string name);
            void GetFileName(out IntPtr name);
            void SetTitle([MarshalAs(UnmanagedType.LPWStr)]string title);
            void SetOkButtonLabel([MarshalAs(UnmanagedType.LPWStr)]string label);
            void SetFileNameLabel([MarshalAs(UnmanagedType.LPWStr)]string label);
            void GetResult(out IShellItem item);
            void AddPlace(IntPtr item,int where);
            void SetDefaultExtension([MarshalAs(UnmanagedType.LPWStr)]string ext);
            void Close(int hr);
            void SetClientGuid(ref Guid id);
            void ClearClientData();
        }
        [ComImport, Guid("43826d1e-e718-42ee-bc55-a1e261c37bfe"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
        interface IShellItem {
            void BindToHandler(IntPtr bc,ref Guid id,ref Guid iid,out IntPtr obj);
            void GetParent(out IntPtr parent);
            void GetDisplayName(uint format,[MarshalAs(UnmanagedType.LPWStr)]out string name);
        }
        public static string Select(Form owner,bool save,string title,string suggested) {
            var cls=new Guid(save?"C0B4E2F3-BA21-4773-8DBA-335EC946EB8B":"DC1C5A9C-E88A-4DDE-A5A1-60F82A20AEF7");
            var dlg=(IFileDialog)Activator.CreateInstance(Type.GetTypeFromCLSID(cls));
            IShellItem item=null;
            try {
                var id=Guid.NewGuid();
                dlg.SetClientGuid(ref id);
                const uint FileSystem=0x40,KeepCwd=8,PathExists=0x800,FileExists=0x1000,
                    NoCreateTest=0x10000,NoLinks=0x100000,NoRecent=0x2000000;
                dlg.SetOptions(FileSystem|KeepCwd|PathExists|NoCreateTest|NoLinks|NoRecent|(save?0:FileExists));
                dlg.SetTitle(title);
                if(save){dlg.SetFileName(suggested);dlg.SetOkButtonLabel("Choose name");}
                int hr=dlg.Show(owner.Handle);
                if(hr==unchecked((int)0x800704C7))return null;
                Marshal.ThrowExceptionForHR(hr);
                dlg.GetResult(out item);
                string result;
                item.GetDisplayName(0x80058000,out result);
                // Windows may return E_FAIL when clearing an isolated dialog state.
                // Each picker uses a new GUID and requests no Recent Documents entry.
                try{dlg.ClearClientData();}catch(COMException ex){
                    if(ex.HResult!=unchecked((int)0x80004005))throw;
                }
                return result;
            } finally {
                if(item!=null)Marshal.FinalReleaseComObject(item);
                Marshal.FinalReleaseComObject(dlg);
            }
        }
    }
}


