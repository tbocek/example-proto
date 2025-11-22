using System.Net.Sockets;

class UdpSender
{
    static void Main()
    {
        Console.WriteLine("connecting...");

        using var udp = new UdpClient();
        udp.Connect("127.0.0.1", 7000);

        byte[] buf = BitConverter.GetBytes((uint)77); // little-endian
       
        udp.Send(buf, buf.Length);

        Console.WriteLine("sent 77!");
    }
}
