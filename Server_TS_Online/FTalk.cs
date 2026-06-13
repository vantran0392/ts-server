using Microsoft.VisualBasic.CompilerServices;
using System;
namespace Server_TS_Online
{
    public class FTalk
    {
        public static void H1(Client _client, byte[] packet)
        {
            _client.idtalking = Class5.smethod_9(new byte[]
			{
				packet[6],
				packet[7]
			});
            int my_MapId = _client._My_MapId;
            _client.idnpctalking = Data.GetDataNpcOnMap(my_MapId, _client.idtalking, DataStructure.Type_NpcOnMap._NpcId);
            int dataNpcOnMap = Data.GetDataNpcOnMap(my_MapId, _client.idtalking, DataStructure.Type_NpcOnMap._SoLuong);
            checked
            {
                int num = _client._My_MapX - Data.GetDataNpcOnMap(my_MapId, _client.idtalking, DataStructure.Type_NpcOnMap._X_First);
                int num2 = _client._My_MapY - Data.GetDataNpcOnMap(my_MapId, _client.idtalking, DataStructure.Type_NpcOnMap._Y_First);
                int idnpctalking = _client.idnpctalking;
                if (idnpctalking != 16080 && idnpctalking != 16004 && idnpctalking != 16011)
                {
                    if (idnpctalking != 16012)
                    {
                        if (!(-150 <= num & num <= 150 & -150 <= num2 & num2 <= 150))
                        {
                            _client.EndTalk();
                            return;
                        }
                        if (dataNpcOnMap == 0)
                        {
                            _client.Typetalk = "NPC";
                            if (idnpctalking == 20001)
                            {
                                int itemOut = 2;

                                if (my_MapId == 0)
                                {
                                    itemOut = 46092;
                                }
                                else
                                {
                                    itemOut = 46092;
                                }
                                _client.Sendpacket("F44402000602");
                                FTalk.MClickItemonMap(_client, itemOut);
                                _client.EndTalk();
                                return;
                            }
                                int step = _client.QuestGetDataNpc(my_MapId, _client.idtalking);
                                if (!Data.GetDataTalkExits(my_MapId, _client.Typetalk, _client.idtalking, step))
                                {
                                    //_client.Sendpacket("F44402000602");
                                    //_client.Sendpacket("F44411001401000000010103" + _client.idtalking.ToString("X2") + "000000000000C830");
                                    _client.EndTalk();
                                    return;
                                }
                                if (Data.GetDataTalkCount(my_MapId, _client.Typetalk, _client.idtalking, step) == 0)
                                {
                                    _client.EndTalk();
                                    return;
                                }
                                _client.Sendpacket("F44402000602");
                                _client.Sendpacket(Data.GetDataTalkString(my_MapId, _client.Typetalk, _client.idtalking, step, _client.talkcount + 1));
                                if ((double)my_MapId == Conversions.ToDouble("10817"))
                                {
                                    FTalk.M18017(_client);
                                    return;
                                }
                                return;
                            }
                            else
                            {
                                if (dataNpcOnMap <= 0)
                                {
                                    return;
                                }
                                DataStructure.Key_NpcOnMap key_NpcOnMap = Data.GetKey_NpcOnMap(my_MapId, _client.idtalking);
                                if (!Data.NpcOnMap.ContainsKey(key_NpcOnMap))
                                {
                                    _client.EndTalk();
                                    return;
                                }
                                DataStructure._NpcOnMap npcOnMap = Data.NpcOnMap[key_NpcOnMap];
                                if (_client._My_IdBattle > 0)
                                {
                                    return;
                                }
                                int npcId = npcOnMap._NpcId;
                                int delay = npcOnMap._Delay;
                                if (delay != 0)
                                {
                                    return;
                                }
                                switch (dataNpcOnMap)
                                {
                                    case 1:
                                        {
                                            DataStructure.TeamDeffender teamdef = default(DataStructure.TeamDeffender);
                                            teamdef._id3 = npcId;
                                            _client._My_TalkingBattle = _client.idtalking;
                                            new TheBattle(_client._My_Id, teamdef, 4712);
                                            return;
                                        }
                                    case 2:
                                    case 4:
                                        return;
                                    case 3:
                                        {
                                            DataStructure.TeamDeffender teamdef2 = default(DataStructure.TeamDeffender);
                                            teamdef2._id2 = npcId;
                                            teamdef2._id3 = npcId;
                                            teamdef2._id4 = npcId;
                                            _client._My_TalkingBattle = _client.idtalking;
                                            new TheBattle(_client._My_Id, teamdef2, 4712);
                                            return;
                                        }
                                    case 5:
                                        {
                                            DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                            teamdef3._id1 = npcId;
                                            teamdef3._id2 = npcId;
                                            teamdef3._id3 = npcId;
                                            teamdef3._id4 = npcId;
                                            teamdef3._id5 = npcId;
                                            _client._My_TalkingBattle = _client.idtalking;
                                            new TheBattle(_client._My_Id, teamdef3, 4712);
                                            return;
                                        }
                                    default:
                                        return;
                                }
                            }
                        }
                    }
                    if (-150 <= num & num <= 150 & -150 <= num2 & num2 <= 150)
                    {
                        _client.Typetalk = "NPC";
                        _client.Sendpacket("F44402000602");
                        _client.Sendpacket("F44411001401000000010603" + _client.idtalking.ToString("X2") + "0000000000000100");
                    }
                    else
                    {
                        _client.EndTalk();
                    }
                }
            }
        public static void H4(Client _client, byte[] packet)
        {
            _client.EndTalk();
        }
        public static void H6(Client _client, byte[] packet)
        {
            if (_client.warpfinish)
            {
                _client.Sendpacket("F44402000504");
                _client.Sendpacket("F44402001408");
                _client.warpfinish = false;
                _client.talkcount = 0;
                _client.idtalking = 0;
                return;
            }
            checked
            {
                if (_client.idtalking > 0)
                {
                    int my_MapId = _client._My_MapId;
                    string typetalk = _client.Typetalk;
                    if (Operators.CompareString(typetalk, "NPC", false) == 0)
                    {
                        int idnpctalking = _client.idnpctalking;
                        if (idnpctalking != 16080 && idnpctalking != 16004 && idnpctalking != 16011)
                        {
                            if (idnpctalking != 16012)
                            {
                                int num = my_MapId;
                                if (num == 10851)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2 && _client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 59411)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1 && _client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12003)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 8 && _client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 59102)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1 && _client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12001)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6 && _client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12003)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 14 && _client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (_client.SelectMenu == 40)
                                {
                                    _client.EndTalk();
                                    return;
                                }
                                int step = _client.QuestGetDataNpc(my_MapId, _client.idtalking);
                                if (!Data.GetDataTalkExits(my_MapId, _client.Typetalk, _client.idtalking, step))
                                {
                                    _client.EndTalk();
                                    return;
                                }
                                int dataTalkCount = Data.GetDataTalkCount(my_MapId, _client.Typetalk, _client.idtalking, step);
                                _client.talkcount++;
                                if (_client.talkcount < dataTalkCount)
                                {
                                    _client.Sendpacket(Data.GetDataTalkString(my_MapId, _client.Typetalk, _client.idtalking, step, _client.talkcount + 1));
                                    return;
                                }
                                if (num == 10851)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            Data.HomdoAddItem(_client._My_Id, 31007, 1);
                                            Data.HomdoAddItem(_client._My_Id, 23095, 1);
                                            int num3 = Data.HomdoGetSlotExits(_client.conn, 23095);
                                            int loai = Data.HomdoGetDataItem(_client.conn, num3)._Loai;
                                            Data.HomdoUseItemTB(_client._My_Id, num3, loai);
                                            Server.ServerSend_EquitItem(_client._My_Id, 23095);
                                            _client.UpdateStatusWhenUseItem();
                                            _client.Sendpacket("F44403001711" + num3.ToString("X2"));
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);

                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 59411)//จุติ1--1
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                    {
                                        int mylvl = _client._My_Lv;
                                        if (mylvl == 200)
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                Data.HomdoAddItem(_client._My_Id, 46170, 1);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Lv, 1);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._TExp, 6);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Point, 100);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._SkillPoint, 40);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Reborn, 1);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Int, 0);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Atk, 0);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Def, 0);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Hpx, 0);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Spx, 0);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Agi, 0);
                                                Data.PlayerUpdateDataId(_client._My_Id, DataStructure.Type_Player._Hair, 14);
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                    }
                                }
                                if (num == 59411)//จุติ2---1
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                    {
                                        int mylvl = _client._My_Lv;
                                        if (mylvl == 200)
                                            if (_client.QuestGetDataNpc(59411, 1) == 1)
                                            {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 2);
                                                _client.EndTalk();
                                                return;
                                            }
                                    }
                                }
                                if (num == 59454)//จุติ2---2
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59411, 1) == 2)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59411)//จุติ2---3
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59454, 1) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 2)
                                            {
                                                Data.HomdoAddItem(_client._My_Id, 29200, 1);
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 3);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59301)//เควสจุติ2---4
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 2)
                                        if ((_client.idtalking == 2) && Data.HomdoGetSlotExits(_client.conn, 29200) != 0)
                                            if ((_client.idtalking == 2) && Data.HomdoGetSlotExits(_client.conn, 29187) != 0)
                                            {
                                                if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                                {
                                                    Data.HomdoRemoveItem(_client._My_Id, 29200, 1);
                                                    Data.HomdoRemoveItem(_client._My_Id, 29187, 1);
                                                    Data.HomdoAddItem(_client._My_Id, 29201, 1);
                                                    _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                    _client.EndTalk();
                                                    return;
                                                }
                                            }
                                }
                                if (num == 59454)//จุติ2---5
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if ((_client.idtalking == 1) && Data.HomdoGetSlotExits(_client.conn, 29201) != 0)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 1)
                                            {
                                                Data.HomdoRemoveItem(_client._My_Id, 29201, 1);
                                                Data.HomdoAddItem(_client._My_Id, 46036, 1);
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 2);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59842)//เควสจุติ2----6
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 2)
                                        if (_client.QuestGetDataNpc(59454, 1) == 2)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                                teamdef3._id1 = 27084;
                                                teamdef3._id2 = 27084;
                                                teamdef3._id3 = 27083;
                                                teamdef3._id4 = 27084;
                                                teamdef3._id5 = 27084;
                                                teamdef3._id6 = 27084;
                                                teamdef3._id7 = 27084;
                                                teamdef3._id8 = 27084;
                                                teamdef3._id9 = 27084;
                                                teamdef3._id10 = 27084;
                                                new TheBattle(_client._My_Id, teamdef3, 1704);
                                                _client._My_WarpingId = 4;
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 30021)//จุติ2---7
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.QuestInsertData(59842, 2, 0, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59301)//เควสจุติ2---8
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59842, 2) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59842)//เควสจุติ2---9
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                    {
                                        int mapid = my_MapId;
                                        Data.Warped(_client._My_Id, mapid, 59841, 1100, 750, 0);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 59841)//เควสจุ2วาป
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 2)
                                    {
                                        int mapid = my_MapId;
                                        Data.Warped(_client._My_Id, mapid, 59842, 555, 555, 0);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 59841)//เควสจุติ2----12
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59842, 2) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                                teamdef3._id1 = 27087;
                                                teamdef3._id2 = 27081;
                                                teamdef3._id3 = 27088;
                                                teamdef3._id4 = 27082;
                                                teamdef3._id5 = 27087;
                                                teamdef3._id6 = 27086;
                                                teamdef3._id7 = 27085;
                                                teamdef3._id8 = 27087;
                                                teamdef3._id9 = 27085;
                                                teamdef3._id10 = 27086;
                                                new TheBattle(_client._My_Id, teamdef3, 0);
                                                _client._My_WarpingId = 20;
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 21451)//จุติ2---13
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.QuestInsertData(59841, 1, 0, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59301)//จุติ2---14
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59841, 1) == 1)
                                        {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 2);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                if (num == 59452)//จุติ2---15
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 3)
                                        if (_client.QuestGetDataNpc(59301, 1) == 2)
                                        {
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 59411)//จุติ2---16
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(59301, 1) == 2)
                                            {
                                                int mylvl = _client._My_Lv;
                                                int myEqip2 = Data.HomdoGetDataItemEquip(_client.conn, 2)._ID;
                                                if (mylvl == 200 & myEqip2 == 19737)
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 4);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 59401)//เควสจุติ2----17
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 2)
                                    if (_client.QuestGetDataNpc(59411, 1) == 4)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                            teamdef3._id1 = 47013;
                                            teamdef3._id2 = 47010;
                                            teamdef3._id3 = 47023;
                                            teamdef3._id4 = 47007;
                                            teamdef3._id5 = 47013;
                                            teamdef3._id6 = 47012;
                                            teamdef3._id7 = 47002;
                                            teamdef3._id8 = 0;
                                            teamdef3._id9 = 47025;
                                            teamdef3._id10 = 47018;
                                            new TheBattle(_client._My_Id, teamdef3, 1704);
                                            _client._My_WarpingId = 10;
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 21411)//จุติ2---18
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.QuestInsertData(59401, 2, 0, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 60462)//เควสจอมทัพ
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                    if (_client.QuestGetDataNpc(59401, 2) == 1)
                                        {
                                            DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                            teamdef3._id1 = 40010;
                                            teamdef3._id2 = 0;
                                            teamdef3._id3 = 27113;
                                            teamdef3._id4 = 0;
                                            teamdef3._id5 = 40010;
                                            teamdef3._id6 = 0;
                                            teamdef3._id7 = 40009;
                                            teamdef3._id8 = 0;
                                            teamdef3._id9 = 40009;
                                            teamdef3._id10 = 0;
                                            new TheBattle(_client._My_Id, teamdef3, 458);
                                            _client._My_WarpingId = 4;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 61103)//เควสกุนซือ
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59401, 2) == 1)
                                        {
                                            DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                            teamdef3._id1 = 40010;
                                            teamdef3._id2 = 0;
                                            teamdef3._id3 = 27113;
                                            teamdef3._id4 = 0;
                                            teamdef3._id5 = 40010;
                                            teamdef3._id6 = 0;
                                            teamdef3._id7 = 40009;
                                            teamdef3._id8 = 0;
                                            teamdef3._id9 = 40009;
                                            teamdef3._id10 = 0;
                                            new TheBattle(_client._My_Id, teamdef3, 458);
                                            _client._My_WarpingId = 4;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 61102)//เควสจอมยุทธ
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        if (_client.QuestGetDataNpc(59401, 2) == 1)
                                        {
                                            DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                            teamdef3._id1 = 40010;
                                            teamdef3._id2 = 0;
                                            teamdef3._id3 = 27113;
                                            teamdef3._id4 = 0;
                                            teamdef3._id5 = 40010;
                                            teamdef3._id6 = 0;
                                            teamdef3._id7 = 40009;
                                            teamdef3._id8 = 0;
                                            teamdef3._id9 = 40009;
                                            teamdef3._id10 = 0;
                                            new TheBattle(_client._My_Id, teamdef3, 458);
                                            _client._My_WarpingId = 4;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 55003)//รับยาสกิวจุส อง
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 3)
                                    if (_client.QuestGetDataNpc(59411, 1) == 4)
                                    {
                                        Data.HomdoAddItem(_client._My_Id, 46106, 1);
                                        _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12003)//รับเยา
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 8)
                                        if ((_client.idtalking == 8) && Data.HomdoGetSlotExits(_client.conn, 31007) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31007, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 41187);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12061)//ขึ้นหอ
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        int My_MapId = _client._My_MapId;
                                        Data.Warped(_client._My_Id, my_MapId, 12921, 453, 1175, 4);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 19021)//เควสอัญเชิญลม
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 19528)//เควสอัญเชิญลม
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                        if (_client.QuestGetDataNpc(19021, 4) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                                teamdef3._id1 = 35028;
                                                teamdef3._id2 = 0;
                                                teamdef3._id3 = 35023;
                                                teamdef3._id4 = 0;
                                                teamdef3._id5 = 35028;
                                                teamdef3._id6 = 0;
                                                teamdef3._id7 = 35028;
                                                teamdef3._id8 = 0;
                                                teamdef3._id9 = 35028;
                                                teamdef3._id10 = 0;
                                                new TheBattle(_client._My_Id, teamdef3, 347);
                                                _client._My_WarpingId = 4;
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 30472)//เควสอัญเชิญลม
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            Data.HomdoAddItem(_client._My_Id, 46152, 1);
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                            _client.QuestInsertData(19528, 1, 0, 1);
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 15012)//เควสอัญเชิญดิน
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 7)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 15524)//เควสอัญเชิญดิน
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 9)
                                        if (_client.QuestGetDataNpc(15012, 7) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                                teamdef3._id1 = 35024;
                                                teamdef3._id2 = 0;
                                                teamdef3._id3 = 35020;
                                                teamdef3._id4 = 0;
                                                teamdef3._id5 = 35024;
                                                teamdef3._id6 = 0;
                                                teamdef3._id7 = 35024;
                                                teamdef3._id8 = 0;
                                                teamdef3._id9 = 35024;
                                                teamdef3._id10 = 0;
                                                new TheBattle(_client._My_Id, teamdef3, 347);
                                                _client._My_WarpingId = 6;
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 25801)//เควสอัญเชิญดิน
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                Data.HomdoAddItem(_client._My_Id, 46149, 1);
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.QuestInsertData(15524, 9, 0, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 11011)//เควสอัญเชิญนำ้
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 5)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 11569)//เควสอัญเชิญนำ้
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                        if (_client.QuestGetDataNpc(11011, 5) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                                teamdef3._id1 = 35026;
                                                teamdef3._id2 = 0;
                                                teamdef3._id3 = 35021;
                                                teamdef3._id4 = 0;
                                                teamdef3._id5 = 35026;
                                                teamdef3._id6 = 0;
                                                teamdef3._id7 = 35026;
                                                teamdef3._id8 = 0;
                                                teamdef3._id9 = 35026;
                                                teamdef3._id10 = 0;
                                                new TheBattle(_client._My_Id, teamdef3, 1706);
                                                _client._My_WarpingId = 4;
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 21749)//เควสอัญเชิญนำ้
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                Data.HomdoAddItem(_client._My_Id, 46150, 1);
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.QuestInsertData(11569, 1, 0, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 18021)//เควสอัญเชิญไฟ
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                if (num == 18513)//เควสอัญเชิญไฟ
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                        if (_client.QuestGetDataNpc(18021, 4) == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                                teamdef3._id1 = 35027;
                                                teamdef3._id2 = 0;
                                                teamdef3._id3 = 35022;
                                                teamdef3._id4 = 0;
                                                teamdef3._id5 = 35027;
                                                teamdef3._id6 = 0;
                                                teamdef3._id7 = 35027;
                                                teamdef3._id8 = 0;
                                                teamdef3._id9 = 35027;
                                                teamdef3._id10 = 0;
                                                new TheBattle(_client._My_Id, teamdef3, 1709);
                                                _client._My_WarpingId = 6;
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 30001)//เควสอัญเชิญไฟ
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                        {
                                            if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                            {
                                                Data.HomdoAddItem(_client._My_Id, 46151, 1);
                                                _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                                _client.QuestInsertData(18513, 1, 0, 1);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                }
                                if (num == 12015)//เควสจุติขุนพล
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 2)
                                    {
                                        Data.HomdoAddItem(_client._My_Id, 46050, 1);
                                        int mapid = my_MapId;
                                        Data.Warped(_client._My_Id, mapid, 12001, 1942, 457, 0);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31130) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31130, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18002); ;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31131) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31131, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18011); ;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31132) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31132, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18014); ;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่4
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31133) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31133, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18010); ;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่5
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31134) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31134, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18015); ;
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่6
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31172) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31172, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18036);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่7
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31173) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31173, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18037);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่8
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31174) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31174, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18038);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่9
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31175) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31175, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18039);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่10
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31176) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31176, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18040);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่11
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31177) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31177, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18041);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่12
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31178) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31178, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18042);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่13
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31179) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31179, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18043);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่14
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31180) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31180, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18044);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่15
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31181) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31181, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18045);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่16
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31135) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31135, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18012);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่17
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31136) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31136, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18007);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12001) //แรกม้าตัวที่ตัวที่18
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                        if ((_client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 31137) != 0)
                                        {
                                            Data.HomdoRemoveItem(_client._My_Id, 31137, 1);
                                            int _My_Id = _client._My_Id;
                                            Data.Addpet(_My_Id, _My_Id = 18013);
                                            _client.EndTalk();
                                            return;
                                        }
                                }
                                if (num == 12924)//หอชั้น1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 12018;
                                        teamdef3._id2 = 12005;
                                        teamdef3._id3 = 12066;
                                        teamdef3._id4 = 12011;
                                        teamdef3._id5 = 12016;
                                        teamdef3._id6 = 12073;
                                        teamdef3._id7 = 12056;
                                        teamdef3._id8 = 12055;
                                        teamdef3._id9 = 12069;
                                        teamdef3._id10 = 12064;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12924)//หอชั้น1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 12018;
                                        teamdef3._id2 = 12005;
                                        teamdef3._id3 = 12066;
                                        teamdef3._id4 = 12011;
                                        teamdef3._id5 = 12016;
                                        teamdef3._id6 = 12073;
                                        teamdef3._id7 = 12056;
                                        teamdef3._id8 = 12055;
                                        teamdef3._id9 = 12069;
                                        teamdef3._id10 = 12064;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12924)//หอชั้น1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 11142;
                                        teamdef3._id2 = 14015;
                                        teamdef3._id3 = 14169;
                                        teamdef3._id4 = 14051;
                                        teamdef3._id5 = 14080;
                                        teamdef3._id6 = 14004;
                                        teamdef3._id7 = 14005;
                                        teamdef3._id8 = 14039;
                                        teamdef3._id9 = 14058;
                                        teamdef3._id10 = 14028;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12925)//หอชั้น2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 11014;
                                        teamdef3._id2 = 11042;
                                        teamdef3._id3 = 11003;
                                        teamdef3._id4 = 11048;
                                        teamdef3._id5 = 11089;
                                        teamdef3._id6 = 11041;
                                        teamdef3._id7 = 11038;
                                        teamdef3._id8 = 11035;
                                        teamdef3._id9 = 11138;
                                        teamdef3._id10 = 11139;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12925)//หอชั้น2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 13010;
                                        teamdef3._id2 = 13015;
                                        teamdef3._id3 = 13034;
                                        teamdef3._id4 = 13020;
                                        teamdef3._id5 = 13029;
                                        teamdef3._id6 = 13036;
                                        teamdef3._id7 = 13027;
                                        teamdef3._id8 = 13037;
                                        teamdef3._id9 = 13088;
                                        teamdef3._id10 = 13093;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12925)//หอชั้น2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14007;
                                        teamdef3._id2 = 14064;
                                        teamdef3._id3 = 14017;
                                        teamdef3._id4 = 14067;
                                        teamdef3._id5 = 14010;
                                        teamdef3._id6 = 14015;
                                        teamdef3._id7 = 14051;
                                        teamdef3._id8 = 14080;
                                        teamdef3._id9 = 14045;
                                        teamdef3._id10 = 14061;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12926)//หอชั้น3-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 15282;
                                        teamdef3._id2 = 14494;
                                        teamdef3._id3 = 14366;
                                        teamdef3._id4 = 14504;
                                        teamdef3._id5 = 14505;
                                        teamdef3._id6 = 14240;
                                        teamdef3._id7 = 14024;
                                        teamdef3._id8 = 10216;
                                        teamdef3._id9 = 14195;
                                        teamdef3._id10 = 14254;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12926)//หอชั้น3-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 12042;
                                        teamdef3._id2 = 14256;
                                        teamdef3._id3 = 12087;
                                        teamdef3._id4 = 14297;
                                        teamdef3._id5 = 12005;
                                        teamdef3._id6 = 14431;
                                        teamdef3._id7 = 12066;
                                        teamdef3._id8 = 14490;
                                        teamdef3._id9 = 12073;
                                        teamdef3._id10 = 12018;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12926)//หอชั้น3-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 13032;
                                        teamdef3._id2 = 13039;
                                        teamdef3._id3 = 13017;
                                        teamdef3._id4 = 13062;
                                        teamdef3._id5 = 13027;
                                        teamdef3._id6 = 13029;
                                        teamdef3._id7 = 13020;
                                        teamdef3._id8 = 13010;
                                        teamdef3._id9 = 13015;
                                        teamdef3._id10 = 13034;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12927)//หอชั้น4-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 11001;
                                        teamdef3._id2 = 11016;
                                        teamdef3._id3 = 11037;
                                        teamdef3._id4 = 11040;
                                        teamdef3._id5 = 11057;
                                        teamdef3._id6 = 11091;
                                        teamdef3._id7 = 11064;
                                        teamdef3._id8 = 11123;
                                        teamdef3._id9 = 13015;
                                        teamdef3._id10 = 11120;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12927)//หอชั้น4-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14273;
                                        teamdef3._id2 = 14111;
                                        teamdef3._id3 = 14079;
                                        teamdef3._id4 = 14393;
                                        teamdef3._id5 = 14183;
                                        teamdef3._id6 = 14449;
                                        teamdef3._id7 = 14052;
                                        teamdef3._id8 = 14119;
                                        teamdef3._id9 = 14274;
                                        teamdef3._id10 = 11029;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12927)//หอชั้น4-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 13024;
                                        teamdef3._id2 = 13013;
                                        teamdef3._id3 = 13038;
                                        teamdef3._id4 = 13030;
                                        teamdef3._id5 = 14020;
                                        teamdef3._id6 = 13017;
                                        teamdef3._id7 = 13039;
                                        teamdef3._id8 = 13016;
                                        teamdef3._id9 = 13025;
                                        teamdef3._id10 = 13032;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12928)//หอชั้น5-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 11006;
                                        teamdef3._id2 = 14355;
                                        teamdef3._id3 = 11044;
                                        teamdef3._id4 = 11065;
                                        teamdef3._id5 = 11057;
                                        teamdef3._id6 = 11040;
                                        teamdef3._id7 = 11016;
                                        teamdef3._id8 = 11071;
                                        teamdef3._id9 = 11062;
                                        teamdef3._id10 = 11036;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12928)//หอชั้น5-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14490;
                                        teamdef3._id2 = 11025;
                                        teamdef3._id3 = 12033;
                                        teamdef3._id4 = 12054;
                                        teamdef3._id5 = 12059;
                                        teamdef3._id6 = 12042;
                                        teamdef3._id7 = 12028;
                                        teamdef3._id8 = 12015;
                                        teamdef3._id9 = 12018;
                                        teamdef3._id10 = 14489;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12928)//หอชั้น5-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14091;
                                        teamdef3._id2 = 14003;
                                        teamdef3._id3 = 14021;
                                        teamdef3._id4 = 11031;
                                        teamdef3._id5 = 14002;
                                        teamdef3._id6 = 14079;
                                        teamdef3._id7 = 14148;
                                        teamdef3._id8 = 14393;
                                        teamdef3._id9 = 14449;
                                        teamdef3._id10 = 14111;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12929)//หอชั้น6-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 12080;
                                        teamdef3._id2 = 12040;
                                        teamdef3._id3 = 12017;
                                        teamdef3._id4 = 12015;
                                        teamdef3._id5 = 12010;
                                        teamdef3._id6 = 12020;
                                        teamdef3._id7 = 14488;
                                        teamdef3._id8 = 12027;
                                        teamdef3._id9 = 12043;
                                        teamdef3._id10 = 12022;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12929)//หอชั้น6-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14487;
                                        teamdef3._id2 = 11045;
                                        teamdef3._id3 = 11026;
                                        teamdef3._id4 = 11020;
                                        teamdef3._id5 = 11066;
                                        teamdef3._id6 = 11105;
                                        teamdef3._id7 = 27022;
                                        teamdef3._id8 = 11021;
                                        teamdef3._id9 = 11031;
                                        teamdef3._id10 = 14252;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12929)//หอชั้น6-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 47029;
                                        teamdef3._id2 = 13003;
                                        teamdef3._id3 = 13005;
                                        teamdef3._id4 = 13009;
                                        teamdef3._id5 = 13018;
                                        teamdef3._id6 = 15088;
                                        teamdef3._id7 = 13014;
                                        teamdef3._id8 = 15166;
                                        teamdef3._id9 = 13002;
                                        teamdef3._id10 = 13012;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12930)//หอชั้น7-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 11034;
                                        teamdef3._id2 = 27032;
                                        teamdef3._id3 = 47004;
                                        teamdef3._id4 = 11018;
                                        teamdef3._id5 = 12010;
                                        teamdef3._id6 = 11024;
                                        teamdef3._id7 = 11074;
                                        teamdef3._id8 = 11010;
                                        teamdef3._id9 = 11047;
                                        teamdef3._id10 = 14225;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12930)//หอชั้น7-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 13016;
                                        teamdef3._id2 = 13002;
                                        teamdef3._id3 = 13014;
                                        teamdef3._id4 = 13009;
                                        teamdef3._id5 = 13012;
                                        teamdef3._id6 = 13008;
                                        teamdef3._id7 = 13132;
                                        teamdef3._id8 = 13021;
                                        teamdef3._id9 = 13032;
                                        teamdef3._id10 = 15052;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 6;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12930)//หอชั้น7-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 12022;
                                        teamdef3._id2 = 12020;
                                        teamdef3._id3 = 12043;
                                        teamdef3._id4 = 12027;
                                        teamdef3._id5 = 15171;
                                        teamdef3._id6 = 15340;
                                        teamdef3._id7 = 12041;
                                        teamdef3._id8 = 15341;
                                        teamdef3._id9 = 12001;
                                        teamdef3._id10 = 12017;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12931)//หอชั้น8-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14597;
                                        teamdef3._id2 = 14283;
                                        teamdef3._id3 = 14009;
                                        teamdef3._id4 = 14284;
                                        teamdef3._id5 = 47014;
                                        teamdef3._id6 = 14066;
                                        teamdef3._id7 = 47028;
                                        teamdef3._id8 = 14285;
                                        teamdef3._id9 = 47028;
                                        teamdef3._id10 = 10039;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12931)//หอชั้น8-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 14252;
                                        teamdef3._id2 = 38107;
                                        teamdef3._id3 = 15241;
                                        teamdef3._id4 = 41036;
                                        teamdef3._id5 = 15088;
                                        teamdef3._id6 = 15166;
                                        teamdef3._id7 = 41052;
                                        teamdef3._id8 = 15242;
                                        teamdef3._id9 = 38116;
                                        teamdef3._id10 = 15231;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12931)//หอชั้น8-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 41247;
                                        teamdef3._id2 = 41348;
                                        teamdef3._id3 = 12136;
                                        teamdef3._id4 = 12139;
                                        teamdef3._id5 = 41088;
                                        teamdef3._id6 = 41296;
                                        teamdef3._id7 = 12164;
                                        teamdef3._id8 = 41235;
                                        teamdef3._id9 = 12126;
                                        teamdef3._id10 = 45169;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12932)//หอชั้น9-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 19005;
                                        teamdef3._id2 = 19006;
                                        teamdef3._id3 = 45233;
                                        teamdef3._id4 = 19016;
                                        teamdef3._id5 = 19014;
                                        teamdef3._id6 = 19013;
                                        teamdef3._id7 = 15069;
                                        teamdef3._id8 = 19008;
                                        teamdef3._id9 = 19011;
                                        teamdef3._id10 = 19015;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12932)//หอชั้น9-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 45224;
                                        teamdef3._id2 = 45061;
                                        teamdef3._id3 = 45042;
                                        teamdef3._id4 = 45076;
                                        teamdef3._id5 = 14485;
                                        teamdef3._id6 = 45186;
                                        teamdef3._id7 = 45066;
                                        teamdef3._id8 = 15282;
                                        teamdef3._id9 = 41377;
                                        teamdef3._id10 = 41131;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12932)//หอชั้น9-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 45039;
                                        teamdef3._id2 = 45105;
                                        teamdef3._id3 = 45001;
                                        teamdef3._id4 = 45114;
                                        teamdef3._id5 = 10007;
                                        teamdef3._id6 = 45240;
                                        teamdef3._id7 = 45230;
                                        teamdef3._id8 = 45008;
                                        teamdef3._id9 = 45258;
                                        teamdef3._id10 = 45232;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12933)//หอชั้น10-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 45037;
                                        teamdef3._id2 = 45073;
                                        teamdef3._id3 = 45148;
                                        teamdef3._id4 = 45006;
                                        teamdef3._id5 = 45005;
                                        teamdef3._id6 = 45002;
                                        teamdef3._id7 = 45199;
                                        teamdef3._id8 = 45082;
                                        teamdef3._id9 = 45220;
                                        teamdef3._id10 = 45042;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12933)//หอชั้น10-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 45171;
                                        teamdef3._id2 = 45147;
                                        teamdef3._id3 = 45141;
                                        teamdef3._id4 = 45183;
                                        teamdef3._id5 = 45125;
                                        teamdef3._id6 = 45013;
                                        teamdef3._id7 = 45034;
                                        teamdef3._id8 = 45068;
                                        teamdef3._id9 = 45218;
                                        teamdef3._id10 = 45062;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 5;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12933)//หอชั้น10-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 45069;
                                        teamdef3._id2 = 11010;
                                        teamdef3._id3 = 45189;
                                        teamdef3._id4 = 45067;
                                        teamdef3._id5 = 11053;
                                        teamdef3._id6 = 45017;
                                        teamdef3._id7 = 45078;
                                        teamdef3._id8 = 45070;
                                        teamdef3._id9 = 45049;
                                        teamdef3._id10 = 45045;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12935)//หอชั้น11-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 45030;
                                        teamdef3._id2 = 45057;
                                        teamdef3._id3 = 45130;
                                        teamdef3._id4 = 45025;
                                        teamdef3._id5 = 45221;
                                        teamdef3._id6 = 12001;
                                        teamdef3._id7 = 45159;
                                        teamdef3._id8 = 45198;
                                        teamdef3._id9 = 45072;
                                        teamdef3._id10 = 12041;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12935)//หอชั้น11-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 47018;
                                        teamdef3._id2 = 47012;
                                        teamdef3._id3 = 15171;
                                        teamdef3._id4 = 47002;
                                        teamdef3._id5 = 47025;
                                        teamdef3._id6 = 27058;
                                        teamdef3._id7 = 27021;
                                        teamdef3._id8 = 10039;
                                        teamdef3._id9 = 27021;
                                        teamdef3._id10 = 27057;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 3;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12935)//หอชั้น11-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 27168;
                                        teamdef3._id2 = 27170;
                                        teamdef3._id3 = 27171;
                                        teamdef3._id4 = 27172;
                                        teamdef3._id5 = 47031;
                                        teamdef3._id6 = 27121;
                                        teamdef3._id7 = 27122;
                                        teamdef3._id8 = 27173;
                                        teamdef3._id9 = 27123;
                                        teamdef3._id10 = 27124;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12936)//หอชั้น12-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 27052;
                                        teamdef3._id2 = 27081;
                                        teamdef3._id3 = 27009;
                                        teamdef3._id4 = 27082;
                                        teamdef3._id5 = 47023;
                                        teamdef3._id6 = 27025;
                                        teamdef3._id7 = 47007;
                                        teamdef3._id8 = 27025;
                                        teamdef3._id9 = 47011;
                                        teamdef3._id10 = 47017;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12936)//หอชั้น12-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 27080;
                                        teamdef3._id2 = 15241;
                                        teamdef3._id3 = 47016;
                                        teamdef3._id4 = 15242;
                                        teamdef3._id5 = 47010;
                                        teamdef3._id6 = 27156;
                                        teamdef3._id7 = 27146;
                                        teamdef3._id8 = 47008;
                                        teamdef3._id9 = 27176;
                                        teamdef3._id10 = 27059;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 3;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12936)//หอชั้น12-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 0;
                                        teamdef3._id7 = 27191;
                                        teamdef3._id8 = 47027;
                                        teamdef3._id9 = 27190;
                                        teamdef3._id10 = 0;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12937)//หอชั้น13-1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 47006;
                                        teamdef3._id2 = 47010;
                                        teamdef3._id3 = 47005;
                                        teamdef3._id4 = 47026;
                                        teamdef3._id5 = 47006;
                                        teamdef3._id6 = 47025;
                                        teamdef3._id7 = 47013;
                                        teamdef3._id8 = 47012;
                                        teamdef3._id9 = 47013;
                                        teamdef3._id10 = 47018;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 4;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12937)//หอชั้น13-2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 40063;
                                        teamdef3._id2 = 40063;
                                        teamdef3._id3 = 40062;
                                        teamdef3._id4 = 40061;
                                        teamdef3._id5 = 40063;
                                        teamdef3._id6 = 40055;
                                        teamdef3._id7 = 40049;
                                        teamdef3._id8 = 40048;
                                        teamdef3._id9 = 40065;
                                        teamdef3._id10 = 40071;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 3;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12937)//หอชั้น13-3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 38093;
                                        teamdef3._id2 = 38096;
                                        teamdef3._id3 = 38097;
                                        teamdef3._id4 = 38098;
                                        teamdef3._id5 = 38093;
                                        teamdef3._id6 = 35022;
                                        teamdef3._id7 = 35021;
                                        teamdef3._id8 = 19030;
                                        teamdef3._id9 = 38156;
                                        teamdef3._id10 = 38154;
                                        new TheBattle(_client._My_Id, teamdef3, 1719);
                                        _client._My_WarpingId = 10;
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12939)//รับของหอ
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 3)
                                        {
                                                 Data.HomdoAddItem(_client._My_Id, 46130, 80);
                                                  int mapid2 = my_MapId;
                                                Data.Warped(_client._My_Id, mapid2, 12061, 555, 555, 4);
                                                _client.EndTalk();
                                                return;
                                            }
                                        }
                                if (num == 12003)
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 14)
                                    // if ((_client.idtalking == 14) && Data.HomdoGetSlotExits(_client.conn, 32012) != 0)
                                    {
                                        //Data.HomdoRemoveItem(_client._My_Id, 32012, 1);
                                        int My_MapId = _client._My_MapId;
                                        Data.Warped(_client._My_Id, my_MapId, 49901, 282, 375, 0);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 49909)//รับของหอ
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 7)
                                    {
                                        Data.HomdoAddItem(_client._My_Id, 46130, 90);
                                        int mapid2 = my_MapId;
                                        Data.Warped(_client._My_Id, mapid2, 12003, 555, 555, 4);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12808)//หุ่นฟาง
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 22012;
                                        teamdef3._id3 = 22012;
                                        teamdef3._id4 = 22012;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 0;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 0;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 0;
                                        new TheBattle(_client._My_Id, teamdef3, 324);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12808)//หุ่นฟาง
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 22012;
                                        teamdef3._id3 = 22012;
                                        teamdef3._id4 = 22012;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 0;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 0;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 0;
                                        new TheBattle(_client._My_Id, teamdef3, 324);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12808)//หุ่นฟาง
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 22012;
                                        teamdef3._id3 = 22012;
                                        teamdef3._id4 = 22012;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 0;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 0;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 0;
                                        new TheBattle(_client._My_Id, teamdef3, 324);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12000)//วาปจับขุน
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 15)
                                    {
                                        int mapid2 = my_MapId;
                                        Data.Warped(_client._My_Id, mapid2, 11031, 1462, 235, 4);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13474)//จับขุนตัวที่1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 42044;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 42044;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 42044;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45275;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 42044;
                                        new TheBattle(_client._My_Id, teamdef3, 1682);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13475)//จับขุนตัวที่2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 42148;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 42148;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 42148;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45276;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 42148;
                                        new TheBattle(_client._My_Id, teamdef3, 1682);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13476)//จับขุนตัวที่3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 21001;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 21001;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 21001;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45277;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 21001;
                                        new TheBattle(_client._My_Id, teamdef3, 1682);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13477)//จับขุนตัวที่4
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 21001;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 21001;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 21001;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45278;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 21001;
                                        new TheBattle(_client._My_Id, teamdef3, 1682);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13478)//จับขุนตัวที่5
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 30002;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 30002;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 30002;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45322;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 30002;
                                        new TheBattle(_client._My_Id, teamdef3, 1682);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13473)//จับขุนตัวที่6
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 6)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 30003;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 45312;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 30003;
                                        teamdef3._id6 = 0;
                                        teamdef3._id7 = 30007;
                                        teamdef3._id8 = 0;
                                        teamdef3._id9 = 30007;
                                        teamdef3._id10 = 0;
                                        new TheBattle(_client._My_Id, teamdef3, 1662);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13479)//จับขุนตัวที่7
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 30003;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 45288;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 30003;
                                        teamdef3._id6 = 29002;
                                        teamdef3._id7 = 30007;
                                        teamdef3._id8 = 29002;
                                        teamdef3._id9 = 30007;
                                        teamdef3._id10 = 29002;
                                        new TheBattle(_client._My_Id, teamdef3, 1662);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13480)//จับขุนตัวที่8
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 30003;
                                        teamdef3._id2 = 37019;
                                        teamdef3._id3 = 45302;
                                        teamdef3._id4 = 37019;
                                        teamdef3._id5 = 30003;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 30007;
                                        teamdef3._id8 = 37016;
                                        teamdef3._id9 = 30007;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 1662);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13481)//จับขุนตัวที่9
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 30010;
                                        teamdef3._id2 = 37018;
                                        teamdef3._id3 = 45316;
                                        teamdef3._id4 = 37018;
                                        teamdef3._id5 = 30010;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 37016;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 1662);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 13482)//จับขุนตัวที่10
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37017;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 37011;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 37017;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 45298;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 4545);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 12000)//วาปจับขุน
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 16)
                                    {
                                        int mapid2 = my_MapId;
                                        Data.Warped(_client._My_Id, mapid2, 11041, 1462, 235, 4);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15895)//จับขุนเมือง2ตัวที่1
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 37003;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 37003;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 37003;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45375;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 37003;
                                        new TheBattle(_client._My_Id, teamdef3, 4545);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15895)//จับขุนเมือง2ตัวที่2
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 37020;
                                        teamdef3._id3 = 0;
                                        teamdef3._id4 = 37020;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 37020;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 45370;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 37020;
                                        new TheBattle(_client._My_Id, teamdef3, 4545);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15895)//จับขุนเมือง2ตัวที่3
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37022;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 45373;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 37022;
                                        teamdef3._id6 = 37020;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 37020;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 37020;
                                        new TheBattle(_client._My_Id, teamdef3, 4545);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15895)//จับขุนเมือง2ตัวที่4
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37022;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 45344;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 37022;
                                        teamdef3._id6 = 37020;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 37020;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 37020;
                                        new TheBattle(_client._My_Id, teamdef3, 4545);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15891)//จับขุนเมือง2ตัวที่5
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 0;
                                        teamdef3._id3 = 45311;
                                        teamdef3._id4 = 0;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 37020;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 4545);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15893)//จับขุนเมือง2ตัวที่6
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 0;
                                        teamdef3._id2 = 37021;
                                        teamdef3._id3 = 45300;
                                        teamdef3._id4 = 37021;
                                        teamdef3._id5 = 0;
                                        teamdef3._id6 = 37021;
                                        teamdef3._id7 = 0;
                                        teamdef3._id8 = 37021;
                                        teamdef3._id9 = 0;
                                        teamdef3._id10 = 37021;
                                        new TheBattle(_client._My_Id, teamdef3, 1650);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15896)//จับขุนเมือง2ตัวที่7
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 1)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37022;
                                        teamdef3._id2 = 37021;
                                        teamdef3._id3 = 45318;
                                        teamdef3._id4 = 37021;
                                        teamdef3._id5 = 37022;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 37016;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 1680);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15896)//จับขุนเมือง2ตัวที่8
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 2)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37022;
                                        teamdef3._id2 = 37021;
                                        teamdef3._id3 = 45319;
                                        teamdef3._id4 = 37021;
                                        teamdef3._id5 = 37022;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 37016;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 1680);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15896)//จับขุนเมือง2ตัวที่9
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 3)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37022;
                                        teamdef3._id2 = 37021;
                                        teamdef3._id3 = 45320;
                                        teamdef3._id4 = 37021;
                                        teamdef3._id5 = 37022;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 37016;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 1680);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 15896)//จับขุนเมือง2ตัวที่10
                                {
                                    int idtalking = _client.idtalking;
                                    if (idtalking == 4)
                                    {
                                        DataStructure.TeamDeffender teamdef3 = default(DataStructure.TeamDeffender);
                                        teamdef3._id1 = 37022;
                                        teamdef3._id2 = 37021;
                                        teamdef3._id3 = 45321;
                                        teamdef3._id4 = 37021;
                                        teamdef3._id5 = 37022;
                                        teamdef3._id6 = 37016;
                                        teamdef3._id7 = 37016;
                                        teamdef3._id8 = 37016;
                                        teamdef3._id9 = 37016;
                                        teamdef3._id10 = 37016;
                                        new TheBattle(_client._My_Id, teamdef3, 1680);
                                        _client.EndTalk();
                                        return;
                                    }
                                }
                                if (num == 11401)
                                {
                                    int idtalking = _client.idtalking;
                                    if (_client.idtalking == 1)
                                    //if (_client.QuestGetDataNpc(59401, 2) == 1)
                                    {
                                        if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 0)
                                        {
                                            _client.QuestUpdateDataNpc(my_MapId, _client.idtalking, 1);
                                           // _client.QuestInsertData(59422, 1, 0, 1);
                                            // _client._My_WarpingId = 5;
                                            _client.EndTalk();
                                            return;
                                        }
                                    }
                                }
                                _client.EndTalk();
                                return;
                            }
                        }
                        switch (_client.SelectMenu)
                        {
                            case 30:
                                {
                                    int int_ = Data.TienTrangGetDataMoney(_client.conn);
                                    _client.Sendpacket("F44403001D0900");
                                    _client.Sendpacket("F44406001D04" + Class5.smethod_12(int_));
                                    _client.Sendpacket("F44402001D05");
                                    _client.Sendpacket("F44402001409");
                                    break;
                                }
                            case 31:
                                {
                                    _client.Sendpacket("F44402001D06");
                                    int num4 = 1;
                                    do
                                    {
                                        num4++;
                                    }
                                    while (num4 <= 50);
                                    _client.Sendpacket("F44402001409");
                                    break;
                                }
                            case 40:
                                _client.EndTalk();
                                return;
                        }
                    }
                    else
                    {
                        if (Operators.CompareString(typetalk, "WARP", false) == 0)
                        {
                            int num5 = my_MapId;
                            if (num5 == 10851)
                            {
                                int idtalking3 = _client.idtalking;
                                if (idtalking3 == 2)
                                {
                                    if (_client.SelectMenu == 31)
                                    {
                                        _client.EndTalk();
                                        return;
                                    }
                                    if (_client.SelectMenu == 30)
                                    {
                                    }
                                }
                            }
                            if (_client.SelectMenu == 40)
                            {
                                _client.EndTalk();
                                return;
                            }
                            int step2 = _client.QuestGetDataNpc(my_MapId, _client.idtalking);
                            int dataTalkCount2 = Data.GetDataTalkCount(my_MapId, _client.Typetalk, _client.idtalking, step2);
                            _client.talkcount++;
                            if (_client.talkcount < dataTalkCount2)
                            {
                                _client.Sendpacket(Data.GetDataTalkString(my_MapId, _client.Typetalk, _client.idtalking, step2, _client.talkcount + 1));
                            }
                            else
                            {
                                int num6 = my_MapId;
                                if (num6 == 10851)
                                {
                                    if (_client.QuestGetDataNpc(my_MapId, _client.idtalking) == 1 & _client.idtalking == 2)
                                    {
                                        int mapid = my_MapId;
                                        Data.Warped(_client._My_Id, mapid, 12003, 555, 555, 4);
                                        _client.talkcount = 0;
                                        _client.idtalking = 0;
                                    }
                                    else
                                    {
                                        _client.EndTalk();
                                    }
                                }
                                else
                                {
                                    if (num6 == 10817)
                                    {
                                        if (_client.idtalking == 1)
                                        {
                                            int mapid2 = my_MapId;
                                            Data.Warped(_client._My_Id, mapid2, 10851, 890, 510, 4);
                                            _client.talkcount = 0;
                                            _client.idtalking = 0;
                                        }
                                        else
                                        {
                                            _client.EndTalk();
                                        }
                                    }
                                    else
                                    {
                                        if (num6 == 57401)//เควสเซียน
                                        {
                                            if (_client.idtalking == 1)
                                                if (_client.QuestGetDataNpc(59401, 2) == 1)
                                                {
                                                    int mapid2 = my_MapId;
                                                    Data.Warped(_client._My_Id, mapid2, 59411, 555, 555, 4);
                                                    Data.HomdoAddItem(_client._My_Id, 46110, 1);
                                                    _client.QuestInsertData(59401, 2, 0, 2);
                                                    _client.talkcount = 0;
                                                    _client.idtalking = 0;
                                                }
                                                else
                                                {
                                                    _client.EndTalk();
                                                }
                                        }
                                        else
                                        {
                                            if (num6 == 60441)//เควสจอมทัพ
                                            {
                                                if (_client.idtalking == 1)
                                                    if (_client.QuestGetDataNpc(59401, 2) == 1)
                                                    {
                                                        int mapid2 = my_MapId;
                                                        Data.Warped(_client._My_Id, mapid2, 60462, 642, 255, 0);
                                                        Data.HomdoAddItem(_client._My_Id, 46124, 1);
                                                        _client.QuestInsertData(59401, 2, 0, 2);
                                                        _client.talkcount = 0;
                                                        _client.idtalking = 0;
                                                    }
                                                    else
                                                    {
                                                        _client.EndTalk();
                                                    }
                                            }
                                            else
                                            {
                                                if (num6 == 61441)//เควสกุนซือ
                                                {
                                                    if (_client.idtalking == 1)
                                                    if (_client.QuestGetDataNpc(59401, 2) == 1)
                                                        {
                                                            int mapid2 = my_MapId;
                                                            Data.Warped(_client._My_Id, mapid2, 61103, 555, 555, 0);
                                                            Data.HomdoAddItem(_client._My_Id, 46121, 1);
                                                            _client.QuestInsertData(59401, 2, 0, 2);
                                                            _client.talkcount = 0;
                                                            _client.idtalking = 0;
                                                        }
                                                        else
                                                        {
                                                            _client.EndTalk();
                                                        }
                                                }
                                                else
                                                {
                                                    if (num6 == 30441)//เควสจอมยุทธ
                                                    {
                                                        if (_client.idtalking == 1)
                                                        if (_client.QuestGetDataNpc(59401, 2) == 1)
                                                            {
                                                                int mapid2 = my_MapId;
                                                                Data.Warped(_client._My_Id, mapid2, 61102, 555, 555, 0);
                                                                Data.HomdoAddItem(_client._My_Id, 46111, 1);
                                                                _client.QuestInsertData(59401, 2, 0, 2);
                                                                _client.talkcount = 0;
                                                                _client.idtalking = 0;
                                                            }
                                                            else
                                                            {
                                                                _client.EndTalk();
                                                            }
                                                    }
                                                        else
                                                        {
                                                            _client.EndTalk();
                                                        }
                                                    }
                                                }
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        public static void H8(Client _client, byte[] packet)
        {
            _client.Typetalk = "WARP";
            _client.idtalking = Class5.smethod_9(new byte[]
			{
				packet[6],
				packet[7]
			});
            int num = (int)packet[6];
            int my_MapId = _client._My_MapId;
            int step = _client.QuestGetDataNpc(my_MapId, _client.idtalking);
            if (Data.GetDataTalkExits(my_MapId, _client.Typetalk, _client.idtalking, step))
            {
                if (Data.GetDataTalkCount(my_MapId, _client.Typetalk, _client.idtalking, step) == 0)
                {
                    _client.EndTalk();
                    return;
                }
                _client.Sendpacket("F44402000602");
                _client.Sendpacket(Data.GetDataTalkString(my_MapId, _client.Typetalk, _client.idtalking, step, checked(_client.talkcount + 1)));
            }
            else
            {
                if (Data.GetDataWarpExits(my_MapId, num))
                {
                    int dataWarp = Data.GetDataWarp(my_MapId, num, DataStructure.Type_Warp._MapId2);
                    int dataWarp2 = Data.GetDataWarp(my_MapId, num, DataStructure.Type_Warp._X);
                    int dataWarp3 = Data.GetDataWarp(my_MapId, num, DataStructure.Type_Warp._Y);
                    int gocnhin = 0;
                    DataStructure.BattleGates_key key = default(DataStructure.BattleGates_key);
                    key._MapId = my_MapId;
                    key._WarpId = num;
                    Class5.smethod_1(my_MapId.ToString() + "    " + num.ToString() + "  " + dataWarp.ToString() + " " + dataWarp2.ToString() + "    " + dataWarp3.ToString());
                    bool flag;
                    flag = Data.Data_BattleGates.ContainsKey(key);
                    if (!flag)
                    {
                        if (_client._My_IdLeader == 0 | _client._My_IdLeader == _client._My_Id)
                        {
                            Data.Warped(_client._My_Id, my_MapId, dataWarp, dataWarp2, dataWarp3, gocnhin);
                        }
                        if (_client._My_IdLeader > 0 & _client._My_IdLeader == _client._My_Id)
                        {
                            if (_client._My_IdMem1 > 0)
                            {
                                Data.Warped(_client._My_IdMem1, my_MapId, dataWarp, dataWarp2, dataWarp3, gocnhin);
                            }
                            if (_client._My_IdMem2 > 0)
                            {
                                Data.Warped(_client._My_IdMem2, my_MapId, dataWarp, dataWarp2, dataWarp3, gocnhin);
                            }
                            if (_client._My_IdMem3 > 0)
                            {
                                Data.Warped(_client._My_IdMem3, my_MapId, dataWarp, dataWarp2, dataWarp3, gocnhin);
                            }
                            if (_client._My_IdMem4 > 0)
                            {
                                Data.Warped(_client._My_IdMem4, my_MapId, dataWarp, dataWarp2, dataWarp3, gocnhin);
                            }
                        }
                    }
                    else
                    {
                        if (flag)
                        {
                            DataStructure.BattleGates battleGates = Data.Data_BattleGates[key];
                            int diahinh = battleGates._Diahinh;
                            DataStructure.TeamDeffender teamdef = default(DataStructure.TeamDeffender);
                            teamdef._id1 = battleGates._1;
                            teamdef._id2 = battleGates._2;
                            teamdef._id3 = battleGates._3;
                            teamdef._id4 = battleGates._4;
                            teamdef._id5 = battleGates._5;
                            teamdef._id6 = battleGates._6;
                            teamdef._id7 = battleGates._7;
                            teamdef._id8 = battleGates._8;
                            teamdef._id9 = battleGates._9;
                            teamdef._id10 = battleGates._10;
                            _client._My_WarpingId = num;
                            new TheBattle(_client._My_Id, teamdef, diahinh);
                        }
                    }
                }
                else
                {
                    _client.EndTalk();
                }
            }
        }
        public static void H9(Client _client, byte[] packet)
        {
            _client.SelectMenu = (int)packet[6];
        }
        public static void M18017(Client _client)
        {
            if ((_client.idtalking == 2 | _client.idtalking == 3 | _client.idtalking == 5 | _client.idtalking == 6) && Data.HomdoGetSlotExits(_client.conn, 32012) != 0)
            {
                Data.HomdoRemoveItem(_client._My_Id, 32012, 1);
                if (_client.idtalking == 2 | _client.idtalking == 3)
                {
                    Data.HomdoAddItem(_client._My_Id, 26012, 1);
                }
                else
                {
                    Data.HomdoAddItem(_client._My_Id, 26031, 1);
                    return;
                }
            }
        }
        public static void MClickItemonMap(Client _client, int ItemID)
        {
            if (Data.HomdoGetSlotExits(_client.conn, ItemID) != 0)
            {
                if (_client.idtalking == 2 | _client.idtalking == 3)
                {
                    Data.HomdoAddItem(_client._My_Id, ItemID, 1);
                }
            }
            else
            {
               
                Data.HomdoAddItem(_client._My_Id, ItemID, 1);
            }
        }
        public static void MClickBoxItem(Client _client, int ItemID, int count)
        {
            if (Data.HomdoGetSlotExits(_client.conn, ItemID) != 0)
            {
                if (_client.idtalking == 2 | _client.idtalking == 3)
                {
                    Data.HomdoAddItem(_client._My_Id, ItemID, count);
                }
            }
            else
            {
                Data.HomdoAddItem(_client._My_Id, ItemID, count);
            }
        }
    }
}